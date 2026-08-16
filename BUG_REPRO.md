# BUG_REPRO

## Bug 是什么
服务层和存储层把 sentinel error 包装丢失，HTTP 错误映射又只做直接相等比较，导致非法 URL、重复别名、 malformed JSON 等客户端错误被返回为 500。

## 如何触发
在项目根目录运行：

```bash
go test ./internal/httpapi -run 'TestWrappedServiceErrorsMapToHTTPStatus|TestServicePreservesSentinelErrorIdentity' -count=1
```

## 错误信息
测试失败，关键报错包括：`duplicate status = 500` 和 `invalid url err = invalid input: invalid target URL... want ErrInvalidInput`。
