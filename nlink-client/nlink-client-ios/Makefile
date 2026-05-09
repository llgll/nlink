.PHONY: build-ios clean

# 编译iOS Framework
build-ios:
	GOOS=ios GOARCH=arm64 CGO_ENABLED=1 gomobile bind -target=ios/arm64 -o NLink.xcframework ./cmd/

# 清理
clean:
	rm -rf NLink.xcframework
