# BUG_REPRO

## Bug 是什么
代理客户端识别、鉴权头解析和限流配置存在协同问题：X-Forwarded-For 首个 IP 没有正确裁剪，小写 bearer token 无法解析，LINKHUB_RATE_WINDOW 解析后没有写回配置。

## 如何触发
在项目根目录运行：

```bash
go test ./internal/middleware -run TestRateLimiterUsesTrimmedForwardedClient -count=1
go test ./internal/auth -run TestParseAuthorizationHeaderTrimsBearerToken -count=1
go test ./internal/config -run TestLoadRateWindowFromEnvironment -count=1
```

## 错误信息
测试失败，关键报错包括：`clientIP = " 203.0.113.7 "`、`malformed authorization header` 和 `RateWindow = 1m0s`。
