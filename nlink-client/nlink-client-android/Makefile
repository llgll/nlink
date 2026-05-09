.PHONY: build-android clean

# 编译Android .so
build-android:
	GOOS=android GOARCH=arm64 CGO_ENABLED=1 gomobile bind -target=android/arm64 -o nlink.aar ./cmd/

# 清理
clean:
	rm -f nlink.aar
