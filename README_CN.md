# fmjson

基于 Go 1.24.13 标准库 `encoding/json` 的 fork，扩展了 field mask 支持。在保留标准库全部 JSON 编解码能力的基础上，通过 struct tag 控制序列化时的字段输出。

## 安装

```bash
go get github.com/bzssm/field_mask_json
```

要求 **Go 1.24+**。

## 快速开始

```go
package main

import (
	"fmt"

	fmjson "github.com/bzssm/field_mask_json"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name,masks:public"`
	Email string `json:"email,masks:private"`
	Age   int    `json:"age,masks:public"`
}

func main() {
	u := User{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 30}

	// 使用 "public" mask，只输出带 masks:public 的字段（以及无 mask 的字段）
	b, _ := fmjson.Marshal(u, "public")
	fmt.Println(string(b))
	// 输出: {"id":1,"name":"Alice","age":30}

	// 不传 mask，输出全部字段（与标准库行为一致）
	b, _ = fmjson.Marshal(u)
	fmt.Println(string(b))
	// 输出: {"id":1,"name":"Alice","email":"alice@example.com","age":30}
}
```

## Tag 语法

在标准 `json` tag 的基础上，增加 `masks:` 选项：

```
json:"字段名,masks:mask1|mask2"
```

- 多个 mask 之间用 `|` 分隔，表示该字段属于这些 mask 中的任意一个
- 可以与 `omitempty` 组合使用：`json:"name,omitempty,masks:public"`
- 没有 `masks:` 的字段不受 mask 过滤影响，始终输出
- mask 名称支持字母、数字、`-` 和 `_`

## 使用场景

### 多 mask 联合（OR 语义）

传入多个 mask 参数时，字段的 mask 列表与传入列表有交集即输出：

```go
type User struct {
	Name  string `json:"name,masks:public"`
	Email string `json:"email,masks:private"`
	Age   int    `json:"age,masks:public|private"`
}

u := User{Name: "Alice", Email: "alice@example.com", Age: 30}
b, _ := fmjson.Marshal(u, "public", "private")
// 输出: {"name":"Alice","email":"alice@example.com","age":30}
```

### 嵌套结构体

mask 过滤会递归应用到嵌套和嵌入的结构体：

```go
type Address struct {
	City    string `json:"city,masks:public"`
	ZipCode string `json:"zip_code,masks:private"`
}
type User struct {
	Name    string  `json:"name,masks:public"`
	Address Address `json:"address"`
}

u := User{Name: "Alice", Address: Address{City: "NYC", ZipCode: "10001"}}
b, _ := fmjson.Marshal(u, "public")
// 输出: {"name":"Alice","address":{"city":"NYC"}}
```

### 与 omitempty 搭配

`omitempty` 仍然正常生效，在 mask 过滤之后对零值字段进一步省略：

```go
type User struct {
	Name  string `json:"name,omitempty,masks:public"`
	Email string `json:"email,masks:public"`
}

u := User{Name: "", Email: "alice@example.com"}
b, _ := fmjson.Marshal(u, "public")
// 输出: {"email":"alice@example.com"}
```

### MarshalIndent

`MarshalIndent` 同样支持 mask 参数：

```go
b, _ := fmjson.MarshalIndent(u, "", "  ", "public")
```

## 错误处理

以下情况会返回错误：

- 传入重复的 mask 名称（如 `Marshal(u, "public", "public")`）
- 传入空字符串或空白字符串作为 mask 名称
- mask 名称包含非法字符（仅允许字母、数字、`-`、`_`）
- tag 中 `masks:` 格式不合法（如 `masks:abc||def`）

## 兼容性

- 不传 mask 参数时，行为与标准库 `encoding/json` 完全一致
- `Unmarshal`、`Decoder`、`Encoder` 等其他 API 与标准库保持一致
