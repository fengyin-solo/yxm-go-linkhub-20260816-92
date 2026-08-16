# BUG_REPRO

## Bug 是什么
自定义短链 code 的大小写语义被破坏。创建混合大小写别名时返回值被改成小写，精确查询和列表过滤也不再保持大小写敏感。

## 如何触发
在项目根目录运行：

```bash
go test ./internal/httpapi -run TestCustomCodeCasePreservedAcrossAPI -count=1
```

## 错误信息
测试失败，关键报错为：`created code = "vipcase9", want VipCase9`。
