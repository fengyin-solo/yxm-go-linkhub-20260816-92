# BUG_REPRO

## Bug 是什么
持久化读取后没有重建短码索引，导致重启后按短码找不到已保存链接；同时 Link.Clone 对 ExpiresAt 做了浅拷贝，调用方修改返回对象会污染存储内状态。

## 如何触发
在项目根目录运行：

```bash
go test ./internal/store -run TestReloadRebuildsCodeIndexAndExpiryIsIsolated -count=1
```

## 错误信息
测试失败，关键报错为：`GetByCode after reload: resource not found`。
