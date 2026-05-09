package monitor

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"go.uber.org/zap"
)

// LogExporter exports statistics and events to files.
type LogExporter struct {
	outputDir string
	logger    *zap.Logger
}

// NewLogExporter creates a new LogExporter.
func NewLogExporter(outputDir string, logger *zap.Logger) *LogExporter {
	return &LogExporter{
		outputDir: outputDir,
		logger:    logger.Named("log-exporter"),
	}
}

// ExportStats exports current statistics to a CSV file.
func (e *LogExporter) ExportStats(stats map[string]interface{}) (string, error) {
	filename := fmt.Sprintf("%s/stats_%s.csv", e.outputDir, time.Now().Format("20060102_150405"))

	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header.
	if err := writer.Write([]string{"metric", "value"}); err != nil {
		return "", fmt.Errorf("write header: %w", err)
	}

	// Write stats.
	for key, value := range stats {
		if err := writer.Write([]string{key, fmt.Sprintf("%v", value)}); err != nil {
			return "", fmt.Errorf("write stat: %w", err)
		}
	}

	e.logger.Info("stats exported", zap.String("file", filename))
	return filename, nil
}

// ExportAlarms exports alarm history to a CSV file.
func (e *LogExporter) ExportAlarms(alarms []*Alarm) (string, error) {
	filename := fmt.Sprintf("%s/alarms_%s.csv", e.outputDir, time.Now().Format("20060102_150405"))

	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header.
	if err := writer.Write([]string{"timestamp", "level", "source", "message"}); err != nil {
		return "", fmt.Errorf("write header: %w", err)
	}

	// Write alarms.
	for _, alarm := range alarms {
		record := []string{
			alarm.Timestamp.Format(time.RFC3339),
			alarm.Level.String(),
			alarm.Source,
			alarm.Message,
		}
		if err := writer.Write(record); err != nil {
			return "", fmt.Errorf("write alarm: %w", err)
		}
	}

	e.logger.Info("alarms exported",
		zap.String("file", filename),
		zap.Int("count", len(alarms)),
	)
	return filename, nil
}

// ExportConnectionLog exports connection events to a file.
func (e *LogExporter) ExportConnectionLog(events []map[string]interface{}) (string, error) {
	filename := fmt.Sprintf("%s/connections_%s.csv", e.outputDir, time.Now().Format("20060102_150405"))

	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header.
	if err := writer.Write([]string{"timestamp", "event", "device_id", "address", "details"}); err != nil {
		return "", fmt.Errorf("write header: %w", err)
	}

	// Write events.
	for _, event := range events {
		record := []string{
			fmt.Sprintf("%v", event["timestamp"]),
			fmt.Sprintf("%v", event["event"]),
			fmt.Sprintf("%v", event["device_id"]),
			fmt.Sprintf("%v", event["address"]),
			fmt.Sprintf("%v", event["details"]),
		}
		if err := writer.Write(record); err != nil {
			return "", fmt.Errorf("write event: %w", err)
		}
	}

	e.logger.Info("connection log exported",
		zap.String("file", filename),
		zap.Int("events", len(events)),
	)
	return filename, nil
}
