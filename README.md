### 上传DICOM 文件到对象存储

```bash
# 调用服务（需提供 proto 文件或使用反射）
grpcurl -plaintext -d '{"name": "Alice"}' localhost:50051 helloworld.Greeter/SayHello
```


####  安装必要工具
```bash
# 安装 Protocol Buffers 编译器（protoc）
# macOS
brew install protobuf

# Ubuntu/Debian
sudo apt install -y protobuf-compiler

# 验证安装
protoc --version

# 安装 Go gRPC 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 确保 $GOPATH/bin 在 PATH 中
export PATH="$PATH:$(go env GOPATH)/bin"
```

#### 生成 Go 代码
在项目根目录执行：
```bash
# 生成 Go 代码
protoc --go_out=. --go-grpc_out=. proto/helloworld.proto
```

#### 你可以用 grpcurl 或自己写一个客户端测试：

使用 grpcurl（推荐）
```bash
# 调用服务（需提供 proto 文件或使用反射）
grpcurl -plaintext -d '{"name": "Alice"}' localhost:50051 helloworld.Greeter/SayHello
```

若启用 gRPC 反射（方便调试），可在服务端添加： 
```go
import "google.golang.org/grpc/reflection"
// 在 RegisterGreeterServer 后添加
reflection.Register(s)
```
