package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/nlink/nlink-server/pkg/codegen"
)

func main() {
	dsn := flag.String("dsn", "", "MySQL DSN (e.g., user:password@tcp(localhost:3306)/nlink_db)")
	flag.Parse()

	if *dsn == "" {
		fmt.Fprintf(os.Stderr, "Usage: migration -dsn 'user:password@tcp(localhost:3306)/nlink_db'\n")
		os.Exit(1)
	}

	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to database successfully")

	// Step 1: Add code columns
	// 步骤1: 添加code字段
	if err := addCodeColumns(db); err != nil {
		log.Fatalf("Failed to add code columns: %v", err)
	}

	// Step 2: Rename device_id to device_key in nl_device
	// 步骤2: 将 nl_device 表中的 device_id 改名为 device_key
	if err := renameDeviceIDToDeviceKey(db); err != nil {
		log.Fatalf("Failed to rename device_id to device_key: %v", err)
	}

	// Step 3: Generate codes for existing records
	// 步骤3: 为已有记录生成Code
	if err := generateCodesForExisting(db); err != nil {
		log.Fatalf("Failed to generate codes: %v", err)
	}

	// Step 4: Add unique indexes
	// 步骤4: 添加唯一索引
	if err := addUniqueIndexes(db); err != nil {
		log.Fatalf("Failed to add unique indexes: %v", err)
	}

	log.Println("Migration completed successfully!")
}

func addCodeColumns(db *sql.DB) error {
	log.Println("Step 1: Adding code columns...")

	columns := []struct {
		table  string
		column string
		def    string
	}{
		{"nl_user", "user_code", "VARCHAR(32) NOT NULL DEFAULT '' COMMENT '用户全局唯一业务Code（格式: USR_ULID）'"},
		{"nl_device", "device_code", "VARCHAR(32) NOT NULL DEFAULT '' COMMENT '设备全局唯一业务Code（格式: DEV_ULID）'"},
		{"nl_ip_alloc", "alloc_code", "VARCHAR(32) NOT NULL DEFAULT '' COMMENT 'IP分配记录全局唯一业务Code（格式: IPO_ULID）'"},
		{"nl_port_forward_rules", "rule_code", "VARCHAR(32) NOT NULL DEFAULT '' COMMENT '端口转发规则全局唯一业务Code（格式: PFR_ULID）'"},
	}

	for _, col := range columns {
		// Check if column already exists
		var count int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?",
			col.table, col.column,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("check column %s.%s: %w", col.table, col.column, err)
		}

		if count > 0 {
			log.Printf("  Column %s.%s already exists, skipping", col.table, col.column)
			continue
		}

		query := fmt.Sprintf("ALTER TABLE `%s` ADD COLUMN `%s` %s AFTER `id`", col.table, col.column, col.def)
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("add column %s.%s: %w", col.table, col.column, err)
		}
		log.Printf("  Added column %s.%s", col.table, col.column)
	}

	return nil
}

func renameDeviceIDToDeviceKey(db *sql.DB) error {
	log.Println("Step 2: Renaming device_id to device_key in nl_device...")

	// Check if device_key column already exists
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'nl_device' AND COLUMN_NAME = 'device_key'",
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("check device_key column: %w", err)
	}

	if count > 0 {
		log.Println("  Column device_key already exists, skipping rename")
		return nil
	}

	// Check if device_id column exists
	err = db.QueryRow(
		"SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'nl_device' AND COLUMN_NAME = 'device_id'",
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("check device_id column: %w", err)
	}

	if count == 0 {
		log.Println("  Column device_id does not exist, skipping rename")
		return nil
	}

	// Rename device_id to device_key
	query := "ALTER TABLE `nl_device` CHANGE COLUMN `device_id` `device_key` VARCHAR(64) NOT NULL COMMENT '设备硬件唯一标识（客户端上报，Windows为BIOS UUID，用于去重注册）'"
	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("rename device_id to device_key: %w", err)
	}

	// Update index name
	// Note: MySQL doesn't support renaming indexes directly, so we drop and recreate
	dropIdx := "ALTER TABLE `nl_device` DROP INDEX IF EXISTS `uk_device_id`"
	if _, err := db.Exec(dropIdx); err != nil {
		log.Printf("  Warning: could not drop old index uk_device_id: %v", err)
	}

	addIdx := "ALTER TABLE `nl_device` ADD UNIQUE INDEX `uk_device_key` (`device_key`)"
	if _, err := db.Exec(addIdx); err != nil {
		// Index might already exist
		log.Printf("  Warning: could not add index uk_device_key: %v", err)
	}

	log.Println("  Renamed device_id to device_key successfully")
	return nil
}

func generateCodesForExisting(db *sql.DB) error {
	log.Println("Step 3: Generating codes for existing records...")

	codeGen := codegen.NewGenerator()

	// Generate user codes
	if err := generateCodes(db, codeGen, "nl_user", "user_code", "id", codegen.EntityUser); err != nil {
		return fmt.Errorf("generate user codes: %w", err)
	}

	// Generate device codes
	if err := generateCodes(db, codeGen, "nl_device", "device_code", "id", codegen.EntityDevice); err != nil {
		return fmt.Errorf("generate device codes: %w", err)
	}

	// Generate ip alloc codes
	if err := generateCodes(db, codeGen, "nl_ip_alloc", "alloc_code", "id", codegen.EntityIPAllocation); err != nil {
		return fmt.Errorf("generate ip alloc codes: %w", err)
	}

	// Generate port forward rule codes
	if err := generateCodes(db, codeGen, "nl_port_forward_rules", "rule_code", "id", codegen.EntityPortForward); err != nil {
		return fmt.Errorf("generate port forward rule codes: %w", err)
	}

	return nil
}

func generateCodes(db *sql.DB, codeGen *codegen.Generator, table, codeCol, idCol string, entityType codegen.EntityType) error {
	// Find records without codes
	query := fmt.Sprintf("SELECT `%s` FROM `%s` WHERE `%s` = '' OR `%s` IS NULL", idCol, table, codeCol, codeCol)
	rows, err := db.Query(query)
	if err != nil {
		return fmt.Errorf("query %s: %w", table, err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("scan %s id: %w", table, err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate %s rows: %w", table, err)
	}

	if len(ids) == 0 {
		log.Printf("  No records need codes in %s", table)
		return nil
	}

	log.Printf("  Generating codes for %d records in %s", len(ids), table)

	// Update each record with a unique code
	updateQuery := fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE `%s` = ?", table, codeCol, idCol)
	stmt, err := db.Prepare(updateQuery)
	if err != nil {
		return fmt.Errorf("prepare update %s: %w", table, err)
	}
	defer stmt.Close()

	for _, id := range ids {
		code := codeGen.Generate(entityType)
		if _, err := stmt.Exec(code, id); err != nil {
			return fmt.Errorf("update %s id=%d: %w", table, id, err)
		}
	}

	log.Printf("  Generated %d codes for %s", len(ids), table)
	return nil
}

func addUniqueIndexes(db *sql.DB) error {
	log.Println("Step 4: Adding unique indexes on code columns...")

	indexes := []struct {
		table string
		index string
		col   string
	}{
		{"nl_user", "uk_user_code", "user_code"},
		{"nl_device", "uk_device_code", "device_code"},
		{"nl_ip_alloc", "uk_alloc_code", "alloc_code"},
		{"nl_port_forward_rules", "uk_rule_code", "rule_code"},
	}

	for _, idx := range indexes {
		// Check if index already exists
		var count int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND INDEX_NAME = ?",
			idx.table, idx.index,
		).Scan(&count)
		if err != nil {
			return fmt.Errorf("check index %s: %w", idx.index, err)
		}

		if count > 0 {
			log.Printf("  Index %s already exists on %s, skipping", idx.index, idx.table)
			continue
		}

		query := fmt.Sprintf("ALTER TABLE `%s` ADD UNIQUE INDEX `%s` (`%s`)", idx.table, idx.index, idx.col)
		if _, err := db.Exec(query); err != nil {
			// Check if it's a duplicate entry error (code collision - very unlikely but handle gracefully)
			if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
				log.Printf("  Warning: duplicate codes detected in %s.%s, regenerating...", idx.table, idx.col)
				// Regenerate conflicting codes
				if err := resolveDuplicateCodes(db, idx.table, idx.col); err != nil {
					return fmt.Errorf("resolve duplicates in %s: %w", idx.table, err)
				}
				// Retry adding index
				if _, err := db.Exec(query); err != nil {
					return fmt.Errorf("add index %s after dedup: %w", idx.index, err)
				}
			} else {
				return fmt.Errorf("add index %s: %w", idx.index, err)
			}
		}
		log.Printf("  Added index %s on %s.%s", idx.index, idx.table, idx.col)
	}

	return nil
}

func resolveDuplicateCodes(db *sql.DB, table, codeCol string) error {
	// Find and regenerate duplicate codes
	query := fmt.Sprintf("SELECT `%s`, COUNT(*) as cnt FROM `%s` GROUP BY `%s` HAVING cnt > 1", codeCol, table, codeCol)

	rows, err := db.Query(query)
	if err != nil {
		return fmt.Errorf("find duplicates: %w", err)
	}
	defer rows.Close()

	codeGen := codegen.NewGenerator()

	var duplicateCodes []string
	for rows.Next() {
		var code string
		var cnt int
		if err := rows.Scan(&code, &cnt); err != nil {
			return fmt.Errorf("scan duplicate: %w", err)
		}
		duplicateCodes = append(duplicateCodes, code)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	// For each duplicate code, regenerate for all but one record
	for _, code := range duplicateCodes {
		// Get all IDs with this code
		idQuery := fmt.Sprintf("SELECT `id` FROM `%s` WHERE `%s` = ?", table, codeCol)
		idRows, err := db.Query(idQuery, code)
		if err != nil {
			return fmt.Errorf("query ids for code %s: %w", code, err)
		}

		var ids []int64
		for idRows.Next() {
			var id int64
			if err := idRows.Scan(&id); err != nil {
				idRows.Close()
				return err
			}
			ids = append(ids, id)
		}
		idRows.Close()

		// Regenerate codes for all but the first
		for _, id := range ids[1:] {
			newCode := codeGen.Generate(getEntityType(table))
			updateQuery := fmt.Sprintf("UPDATE `%s` SET `%s` = ? WHERE `id` = ?", table, codeCol)
			if _, err := db.Exec(updateQuery, newCode, id); err != nil {
				return fmt.Errorf("regenerate code for %s id=%d: %w", table, id, err)
			}
		}
	}

	return nil
}

func getEntityType(table string) codegen.EntityType {
	switch table {
	case "nl_user":
		return codegen.EntityUser
	case "nl_device":
		return codegen.EntityDevice
	case "nl_ip_alloc":
		return codegen.EntityIPAllocation
	case "nl_port_forward_rules":
		return codegen.EntityPortForward
	default:
		return codegen.EntityUser
	}
}
