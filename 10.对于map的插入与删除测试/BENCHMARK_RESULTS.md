# Map 插入与删除基准测试结果

## 测试环境

- CPU：AMD Ryzen 7 H 255 w/ Radeon 780M Graphics
- 操作系统：Windows
- Go 并发设置：`GOMAXPROCS=16`（输出中的 `-16`）

> 本基准未使用并行测试；`-16` 表示 Go 运行时可使用 16 个逻辑处理器，并不表示有 16 个 goroutine 同时读写同一个 map。

## 原始结果

```text
BenchmarkMapPrepopulatedBool-16             1220            898083 ns/op            1320 B/op          0 allocs/op
BenchmarkMapInsertDelete-16                  412           2806550 ns/op            4628 B/op          0 allocs/op
PASS
ok      map-benchmark   2.855s
```

## 方案说明

| 基准项 | 实现方式 |
| --- | --- |
| `BenchmarkMapPrepopulatedBool` | 预先将 `1` 到 `m` 的所有 key 插入 `map[int]bool`，插入和删除操作分别写入 `true` 和 `false`。 |
| `BenchmarkMapInsertDelete` | 插入时写入 key，删除时调用 Go 内置的 `delete`。 |

两种方案使用同一份固定随机种子的操作序列，因此结果可以直接比较。

## 结果解读

| 指标 | 预置 key + bool | 直接插入 / 删除 |
| --- | ---: | ---: |
| 每批操作耗时 | 898,083 ns（约 0.898 ms） | 2,806,550 ns（约 2.807 ms） |
| 相对耗时 | 1.00 倍 | 3.12 倍 |
| 相对性能 | 基准 | 慢约 68% |
| 平均内存字节数 | 1,320 B/op | 4,628 B/op |

预置 key + bool 的方案约快 **3.12 倍**，相对直接插入 / 删除减少约 **68%** 的耗时。

`ns/op` 中的 `op` 是一次完整的基准循环，即连续执行 `map_n` 次随机操作，而不是一次单独的 map 操作。若本次使用默认参数 `map_n=100000`，可近似换算为：

| 方案 | 单次随机操作的平均耗时 |
| --- | ---: |
| 预置 key + bool | 约 8.98 ns |
| 直接插入 / 删除 | 约 28.07 ns |

如果此次运行修改过 `map_n`，应按“每批耗时 ÷ 实际 `map_n`”重新换算。

`B/op` 表示平均每批操作关联的内存字节数。直接插入 / 删除更高，通常与 map 增长和桶结构维护有关。`allocs/op` 显示为 `0` 是平均值经过取整后的结果，不等于整个运行过程绝对没有分配。

## 结论

当 key 的范围 `m` 已知、且提前保存 `m` 个 key 的常驻内存可以接受时，推荐使用“预置 key + bool 状态”方案。它避免了反复插入、删除和 map 结构变化带来的额外开销。

如果 `m` 非常大，而实际出现的 key 很少，预置所有 key 可能带来较高的常驻内存成本；此时直接插入 / 删除可能更合适。

## 复现命令

```powershell
go test -run '^$' -bench BenchmarkMap -benchmem -map_n=100000 -map_m=10000
```

请在记录新的测试结果时，同时记录 `map_n` 和 `map_m`，以便正确比较不同运行之间的结果。
