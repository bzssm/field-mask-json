package fmjson

import (
	"testing"
)

// 基本 mask 过滤
func TestMaskBasicFilter(t *testing.T) {
	type User struct {
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
		Age   int    `json:"age,masks:public"`
	}
	u := User{Name: "Alice", Email: "alice@example.com", Age: 30}

	b, err := Marshal(u, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice","age":30}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 多 mask 联合（OR 语义）
func TestMaskMultipleMasks(t *testing.T) {
	type User struct {
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
		Age   int    `json:"age,masks:public|private"`
	}
	u := User{Name: "Alice", Email: "alice@example.com", Age: 30}

	b, err := Marshal(u, "public", "private")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice","email":"alice@example.com","age":30}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 无 mask tag 的字段始终输出
func TestMaskFieldWithoutTag(t *testing.T) {
	type User struct {
		ID    int    `json:"id"`
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
	}
	u := User{ID: 1, Name: "Alice", Email: "alice@example.com"}

	b, err := Marshal(u, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"id":1,"name":"Alice"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// omitempty 与 masks 的交互
func TestMaskWithOmitempty(t *testing.T) {
	type User struct {
		Name  string `json:"name,omitempty,masks:public"`
		Email string `json:"email,masks:public"`
	}
	u := User{Name: "", Email: "alice@example.com"}

	b, err := Marshal(u, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"email":"alice@example.com"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 嵌套结构体递归应用
func TestMaskNestedStruct(t *testing.T) {
	type Address struct {
		City    string `json:"city,masks:public"`
		ZipCode string `json:"zip_code,masks:private"`
	}
	type User struct {
		Name    string  `json:"name,masks:public"`
		Address Address `json:"address"`
	}
	u := User{
		Name:    "Alice",
		Address: Address{City: "NYC", ZipCode: "10001"},
	}

	b, err := Marshal(u, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice","address":{"city":"NYC"}}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 嵌入（匿名）结构体
func TestMaskEmbeddedStruct(t *testing.T) {
	type Base struct {
		ID int `json:"id,masks:public"`
	}
	type User struct {
		Base
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
	}
	u := User{Base: Base{ID: 1}, Name: "Alice", Email: "alice@example.com"}

	b, err := Marshal(u, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"id":1,"name":"Alice"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// Map 类型不受 mask 影响
func TestMaskMapUnaffected(t *testing.T) {
	m := map[string]string{"name": "Alice", "email": "alice@example.com"}

	b, err := Marshal(m, "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"email":"alice@example.com","name":"Alice"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 重复 mask 报错
func TestMaskDuplicateError(t *testing.T) {
	type User struct {
		Name string `json:"name,masks:public"`
	}
	u := User{Name: "Alice"}

	_, err := Marshal(u, "public", "public")
	if err == nil {
		t.Fatal("expected error for duplicate masks")
	}
}

// 无效 mask（空字符串）报错
func TestMaskEmptyNameError(t *testing.T) {
	type User struct {
		Name string `json:"name,masks:public"`
	}
	u := User{Name: "Alice"}

	_, err := Marshal(u, "")
	if err == nil {
		t.Fatal("expected error for empty mask name")
	}
}

// 无效 mask（空白字符串）报错
func TestMaskBlankNameError(t *testing.T) {
	type User struct {
		Name string `json:"name,masks:public"`
	}
	u := User{Name: "Alice"}

	_, err := Marshal(u, "  ")
	if err == nil {
		t.Fatal("expected error for blank mask name")
	}
}

// 无效 mask（非法字符）报错
func TestMaskInvalidCharError(t *testing.T) {
	type User struct {
		Name string `json:"name,masks:public"`
	}
	u := User{Name: "Alice"}

	_, err := Marshal(u, "public!")
	if err == nil {
		t.Fatal("expected error for invalid mask character")
	}
}

// 无效 tag 格式报错
func TestMaskInvalidTagError(t *testing.T) {
	type Bad struct {
		Name string `json:"name,masks:abc||def"`
	}
	b := Bad{Name: "Alice"}

	_, err := Marshal(b, "abc")
	if err == nil {
		t.Fatal("expected error for invalid masks tag")
	}
}

// 无 mask 参数时完整输出
func TestMaskNoMaskFullOutput(t *testing.T) {
	type User struct {
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
		Age   int    `json:"age"`
	}
	u := User{Name: "Alice", Email: "alice@example.com", Age: 30}

	b, err := Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice","email":"alice@example.com","age":30}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// MarshalIndent 传递 masks
func TestMaskMarshalIndent(t *testing.T) {
	type User struct {
		Name  string `json:"name,masks:public"`
		Email string `json:"email,masks:private"`
	}
	u := User{Name: "Alice", Email: "alice@example.com"}

	b, err := MarshalIndent(u, "", "  ", "public")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := "{\n  \"name\": \"Alice\"\n}"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 字段在多个 mask 中（OR 语义：字段 masks 和用户 masks 有交集则输出）
func TestMaskFieldMultipleMasks(t *testing.T) {
	type User struct {
		Name  string `json:"name,masks:public|admin"`
		Email string `json:"email,masks:admin"`
		Age   int    `json:"age,masks:public"`
	}
	u := User{Name: "Alice", Email: "alice@example.com", Age: 30}

	// 只用 admin mask
	b, err := Marshal(u, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice","email":"alice@example.com"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// 使用带横杠和下划线的 mask 名
func TestMaskSpecialChars(t *testing.T) {
	type User struct {
		Name string `json:"name,masks:my-mask"`
		Age  int    `json:"age,masks:my_mask"`
	}
	u := User{Name: "Alice", Age: 30}

	b, err := Marshal(u, "my-mask")
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	want := `{"name":"Alice"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
