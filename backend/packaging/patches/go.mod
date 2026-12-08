// 这个文件是一个**模块边界**,不是要给谁 import 的模块。
//
// packaging/patches/ 下是内核补丁集的原样副本:sing-box 新增的 .go 平铺在目录里,
// mihomo 的 deps/ 是整棵本地分叉。它们不属于后端模块,也编不过(缺依赖、包名混杂)。
// 没有这行 go.mod,`go vet ./...` / `go test ./...` 会顺着目录走进去,后端 CI 直接红。
// 有了它,Go 把这里当成独立模块,父模块的 ./... 不再包含它。
//
// gofmt 不看模块边界,仍然会扫进来 —— 那一条在 .github/workflows/backend.yml 里排除。
module openbox.local/packaging/patches

go 1.25
