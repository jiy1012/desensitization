# desensitization

Go 1.21+，无第三方依赖。通过结构体标签对 API 响应**原地脱敏**。

```go
import "github.com/jiy1012/desensitization"

type User struct {
    Phone string `json:"phone" desensitization:"PHONE"`
    Email string `json:"email" desensitization:"EMAIL"`
    Name string `json:"name" desensitization:"CHINESE_NAME"`
    IDCard string `json:"id_card" desensitization:"CHINESE_IDCARD"`
}

func response() (*User, error) {
    u := &User{Phone: "13812345678", Email: "example@example.com"}
    if err := desensitization.Desensitization(u); err != nil {
        return nil, err // 不要继续输出部分脱敏的数据
    }
    return u, nil // 138****5678, ex***le@example.com
}
```

## 处理范围与错误

- 顶层结构体、数组请传指针；按值传入返回 `ErrParamsShouldBePtr`。切片和 Map 可以直接传入。nil 跳过。
- 遍历导出字段和嵌入结构体（包括小写类型的匿名嵌入及其指针，与 `encoding/json` 的字段提升一致），支持多级指针、接口、嵌套结构体、数组、切片和 Map 值。Map 键不脱敏。没有标签的普通字符串不会自动识别敏感信息。
- 指针和接口会解包；容器上的标签逐项应用到元素或 Map 值。结构体一般应在其内部字段标注规则；直接给结构体加标签时，该规则处理整个结构体。
- 原地修改会影响共享引用。请使用独立的响应对象，不要并发修改同一对象。共享字段可能被处理多次，自定义规则宜保持幂等。
- 循环引用返回 `ErrCycle`，指针、接口、切片、Map 的嵌套层数超过 10000 返回 `ErrDepth`（结构体和数组不计层数，链表每个节点计一层）。未知规则返回 `ErrTypeNotFound`，无法写回的规则结果返回 `ErrInvalidResult`（包括自定义规则对字符串字段返回整数，避免 Go 把整数按 rune 转成乱码）。通过 `errors.Is` 判断包装后的错误。发生错误不回滚，调用方必须丢弃此次结果。

## 内置规则

字符串规则支持命名字符串类型。空字符串保持为空，非法 UTF-8 隐藏为 `****`。非字符串传给字符串规则会返回错误，不再 panic。

| 标签 | 行为 |
| --- | --- |
| `PHONE` | 数字号码隐藏中间四位，11 位保留前三后四；不足七位或含区号加号、空格等非数字格式时全部隐藏。支持再次处理已遮盖的中间四位。 |
| `EMAIL` | 保留域名；前缀 1 字全隐藏，2 字留首字，3–5 字留首尾各一字，其余留首尾各两字。缺少或重复 @、前后为空等输入全部隐藏。不是完整邮件地址验证器。 |
| `CHINESE_NAME` | 按 Unicode 码点处理；1 字全隐藏，2 字留末字，3–5 字留首尾各一字，其余留首尾各两字。 |
| `CHINESE_IDCARD` | 去除首尾空白，15 或 18 位保留前三后四，允许 18 位末尾 X/x 和中段已遮盖的星号；异常格式全部隐藏，不校验生日及校验码。 |
| `MASK` | 按字符数计算，最多露出总长的三分之一：首尾各保留 `min(长度/6, 4)` 字，中间替换为四个星号；不足 6 字全部隐藏。例如 `abcdef` → `a****f`，`abcdefghijkl` → `ab****kl`。 |
| `EMPTY` | 作为结构体标签时把字段置为零值，适用于任意类型（如 `int`、`time.Time`）；通过 `OperateByRule` 直接调用时返回空字符串。 |

## 自定义规则

```go
type Hide struct{}

func (Hide) Desensitization(in any) (any, error) {
    return "[hidden]", nil
}

func register() error {
    return desensitization.RegisterDesensitizer("HIDE", Hide{})
}
```

注册后使用 `desensitization:"HIDE"` 或 `desensitization.OperateByRule("HIDE", value)`。重复注册替换同名规则，空白名称与 nil 操作器被拒绝。注册表支持并发读写；规则自身须支持并发、避免 panic，结果须可赋值或转换为目标类型。建议在启动时完成注册。

## 测试

```sh
go test -coverpkg=./... ./...
go vet ./...
go test -race ./...
go test -fuzz=FuzzRules -fuzztime=10s .
go test -bench=. -benchmem -count=3 ./benchmark
```
