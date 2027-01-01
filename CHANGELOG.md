# Changelog

## v0.1.4
_发布日期：2027-01-01_

- build: 依赖升级到 `go-sql-based-storage` v0.1.6（Health 的 nil 接收者守卫：零值方言上调用探活不再 SIGSEGV）。
- ci: workflow 改用 `go-version-file` 读取 go.mod 的 Go 版本，不再写死 1.23/1.25

## v0.1.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.2
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.1
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace

## v0.1.2
_发布日期：2026-12-30_

### 测试

- 临时探针 zz_* 转正为正式回归测试

