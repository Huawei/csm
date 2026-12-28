## Why

集中式存储（OceanStor）的 lun、filesystem、pv 指标当前缺少租户（vstore）维度标签，运维人员无法按租户维度对存储指标进行筛选和聚合。vstore 指标已有租户标签（vstore_id/vstore_name），但 lun/filesystem/pv 指标尚未补充，导致监控数据在多租户场景下缺乏可区分性。

## What Changes

- 为集中式存储 `lun` 采集器的对象指标和性能指标新增 `vstore_id`、`vstore_name` 两个 Prometheus 标签
- 为集中式存储 `filesystem` 采集器的对象指标和性能指标新增 `vstore_id`、`vstore_name` 两个 Prometheus 标签
- 为 `pv` 采集器的对象指标和性能指标新增 `vstore_id`、`vstore_name` 两个 Prometheus 标签（PV 通过 merge 逻辑从底层 lun/filesystem 数据继承 vstore 字段）
- 当存储 API 未返回 `vstoreId`/`vstoreName` 时（如 OceanStor V3/V5），使用默认值 `"0"` / `"System_vStore"`，与现有 vstore 指标保持一致
- 重构 `buildNameMapping` / `MergePerformance` 机制，使性能指标的 nameMapping 携带完整原始对象数据（而非仅 id→name 映射），从而让性能指标的标签能访问原始对象中的 vstore 字段
- 上述改动仅影响集中式存储（OceanStor），分布式存储（FusionStorage）的标签逻辑保持隔离，后续可独立扩展

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `prometheus-metrics`: LUN 指标、文件系统指标、PV 指标的标签列表新增 `vstore_id` 和 `vstore_name` 标签；性能指标的数据合并机制从 id→name 映射改为完整对象数据透传

## Impact

- **provider/collectdef/defs/lun.go** — ObjectLabels 和 PerfLabels 新增 vstore 标签定义
- **provider/collectdef/defs/filesystem.go** — ObjectLabels 和 PerfLabels 新增 vstore 标签定义
- **provider/collectdef/transform.go** — 新增 VstoreIDWithDefault / VstoreNameWithDefault TransformFunc
- **provider/collectdef/mustregister.go** — buildNameMapping 改为返回 `map[string]map[string]string`（完整对象数据），MergePerformance 签名和逻辑适配
- **provider/cmicore/collector_performance.go** — MergePerformance 签名变更，合并完整对象字段而非仅 ObjectName
- **server/prometheus-exporter/collector/pv_collector.go** — pvLabelSlice、pvLabelParseMap、pvObjectMetricsLabelMap、pvPrometheusMetricsLabelMap 新增 vstore 标签
- **测试文件** — mustregister_test.go、collector_performance_test.go、transform_test.go、defs_test.go 等适配签名变更和新增标签验证
- **向后兼容性** — MergePerformance 签名变更为 **BREAKING**（内部 API，不影响外部调用方）；Prometheus 指标新增标签对下游查询无破坏性影响（Prometheus 自动适配新增标签）
