# BUG_REPRO

## Bug 是什么
短链过期边界处理提前了一纳秒，恰好处于过期时间的链接被当作已过期；同时过期短链的点击记录会被错误写回。

## 如何触发
在项目根目录运行：

```bash
go test ./internal/service -run 'TestLinkAvailableAtExactExpiryInstant|TestExpiredRedirectDoesNotCountClicks' -count=1
```

## 错误信息
测试失败，关键报错包括：`Resolve at exact expiry returned error: link resource not found: expired` 和 `expired click count = 1, want 0`。
