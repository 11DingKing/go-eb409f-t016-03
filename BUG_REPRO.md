# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

配置文件报错的类型判不出来了，帮我修一下。

现象：

1. 我们的部署工具会加载 JSON 配置文件，并用 errors.As / errors.Is 判断返回的错误属于哪一类：JSON 内容坏了就提示「配置文件格式错误」，文件读不出来就提示「路径或权限问题」。
2. 现在给一个内容是 {not json 的配置文件，返回的错误消息还是 parse config <path>: invalid character 'n' looking for beginning of object key string，但 errors.Unwrap 拿到的是 nil，errors.As 到 *json.SyntaxError 也匹配不上，部署工具只能退回去比错误字符串。
3. 字段类型写错也一样，比如 {"port": "58393"}，匹配不到 *json.UnmarshalTypeError，拿不到出错的字段名。
4. 但路径指向一个目录这类 I/O 失败仍然能被 errors.As 匹配到 *fs.PathError，所以只有一部分失败丢了信息，这也是最让人困惑的地方。
5. 缺省行为没变：路径为空或者文件不存在时，仍然返回默认配置且不报错。

复现：写一个内容非法的 JSON 配置文件，加载它，然后对返回的错误做 errors.Unwrap 和 errors.As(*json.SyntaxError)。

期望行为：
- 配置加载失败时返回的错误要保留原始错误链：errors.Unwrap 非 nil，errors.As 能匹配到 *json.SyntaxError 或 *json.UnmarshalTypeError，并且能取到 Offset / Field；
- 错误消息里仍然带着配置文件路径；
- I/O 失败仍然可以匹配 *fs.PathError；空路径与文件缺失仍然返回默认配置、不报错。

修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t016-03
- 仓库地址：https://github.com/11DingKing/go-eb409f-t016-03.git
- parent SHA：ff407cca73a8afbb16eb0dabea080dc312b7d0c7

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t016-03.git bug-repro
cd bug-repro
git checkout --detach ff407cca73a8afbb16eb0dabea080dc312b7d0c7
go test -timeout=120s ./internal/config/ -run "TestLoadMalformedJSONErrorUnwraps|TestLoadTypeMismatchErrorUnwraps|TestLoadUnreadableFileErrorUnwraps" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/config/ -run "TestLoadMalformedJSONErrorUnwraps|TestLoadTypeMismatchErrorUnwraps|TestLoadUnreadableFileErrorUnwraps" -count=1 -v
=== RUN   TestLoadMalformedJSONErrorUnwraps
    config_error_test.go:31: expected the returned error to wrap its cause, got a flat error: "parse config /tmp/TestLoadMalformedJSONErrorUnwraps967303139/001/config.json: invalid character 'n' looking for beginning of object key string"
--- FAIL: TestLoadMalformedJSONErrorUnwraps (0.00s)
=== RUN   TestLoadTypeMismatchErrorUnwraps
    config_error_test.go:57: expected the error to unwrap to *json.UnmarshalTypeError, got *errors.errorString: "parse config /tmp/TestLoadTypeMismatchErrorUnwraps3550414417/001/config.json: json: cannot unmarshal string into Go struct field Config.port of type int"
--- FAIL: TestLoadTypeMismatchErrorUnwraps (0.00s)
=== RUN   TestLoadUnreadableFileErrorUnwraps
--- PASS: TestLoadUnreadableFileErrorUnwraps (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/config	0.029s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/config/ -run "TestLoadMalformedJSONErrorUnwraps|TestLoadTypeMismatchErrorUnwraps|TestLoadUnreadableFileErrorUnwraps" -count=1 -v
=== RUN   TestLoadMalformedJSONErrorUnwraps
    config_error_test.go:31: expected the returned error to wrap its cause, got a flat error: "parse config /tmp/TestLoadMalformedJSONErrorUnwraps4288333670/001/config.json: invalid character 'n' looking for beginning of object key string"
--- FAIL: TestLoadMalformedJSONErrorUnwraps (0.00s)
=== RUN   TestLoadTypeMismatchErrorUnwraps
    config_error_test.go:57: expected the error to unwrap to *json.UnmarshalTypeError, got *errors.errorString: "parse config /tmp/TestLoadTypeMismatchErrorUnwraps1678056900/001/config.json: json: cannot unmarshal string into Go struct field Config.port of type int"
--- FAIL: TestLoadTypeMismatchErrorUnwraps (0.00s)
=== RUN   TestLoadUnreadableFileErrorUnwraps
--- PASS: TestLoadUnreadableFileErrorUnwraps (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/config	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/config/ -run 'TestLoadMalformedJSONErrorUnwraps|TestLoadTypeMismatchErrorUnwraps|TestLoadUnreadableFileErrorUnwraps' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为与错误链：errors.Unwrap 非 nil、errors.As 命中 *json.SyntaxError（Offset > 0）与 *json.UnmarshalTypeError（Field == "port"）、I/O 失败命中 *fs.PathError、消息中包含配置文件路径；断言错误链与目标错误类型，不断言错误文本内容
6. 不得通过修改或跳过测试、放宽断言使结果变绿
