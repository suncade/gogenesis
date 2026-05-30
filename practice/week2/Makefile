.PHONY: proto-gen-all clean

# 生成所有 proto 代码
proto-gen-all:
	@echo "生成 proto 代码..."
	@protoc -I. \
		-I../../third_party/googleapis \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
		proto/user.proto
	@echo "proto 代码生成完成！"

# 清理生成的代码
clean:
	@echo "清理生成的代码..."
	@rm -f proto/*.pb.go
	@echo "清理完成！"