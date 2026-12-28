## Context

CSM 的 Prometheus 指标导出存在三条并行路径：

1. **DefCollector 路径（lun/filesystem 直接指标）**：声明式 ObjectDef 定义 ObjectLabels/PerfLabels，通过 `ConvertMapToResponse` 将存储 REST API 返回的 `map[string]interface{}` 转为 `map[string]string` 作为 Detail.Data，DefCollector 从中按 SourceKey 解析标签值。
2. **PVCollector 路径（pv 合并指标）**：命令式 PVCollector，通过 `mergeKubePVAndStorageInfo` 将 K8s PV 数据与底层 lun/filesystem 数据合并，再按 `pvLabelParseMap` 解析标签。
3. **VStore 指标路径**：已实现 vstore_id/vstore_name 标签，数据来源于 K8s StorageBackendContent CR。

当前 lun/filesystem 的对象指标和性能指标均无租户标签。PV 指标同样无租户标签。vstore 指标已有租户标签但与 lun/filesystem/pv 指标割裂，无法跨指标关联租户维度。

**约束**：
- OceanStor REST API 仅 V6 返回 `vstoreId`/`vstoreName`（camelCase），V3/V5 不返回
- 性能数据只有 `object_id` + 指标值，不包含 vstore 字段，需通过对象数据关联
- 改动仅限集中式存储（OceanStor），分布式存储（FusionStorage）后续独立扩展
- MergePerformance 等公共逻辑不可硬编码集中式存储特有字段名

## Success Criteria

1. `huawei_storage_lun_*`、`huawei_storage_filesystem_*`、`huawei_storage_pv_*` 所有对象和性能指标均携带 `vstore_id` 和 `vstore_name` 标签
2. V6 存储返回的 vstore 字段正确透传到指标标签
3. V3/V5 存储不返回 vstore 字段时，标签值为默认值 `"0"` / `"System_vStore"`
4. 集中式与分布式存储的 vstore 标签逻辑完全隔离，分布式存储的 ObjectDef 不受影响
5. 所有现有测试通过，新增标签有测试覆盖

## Goals / Non-Goals

**Goals:**
- 为集中式存储 lun/filesystem/pv 的对象指标和性能指标添加 vstore_id/vstore_name 标签
- 重构性能指标的 nameMapping 机制为完整对象数据透传，使性能标签能访问原始对象的所有字段
- 在公共逻辑层不硬编码任何存储类型特有的字段名，通过 ObjectDef 的 LabelDef.SourceKey 声明式隔离

**Non-Goals:**
- 不改动分布式存储（FusionStorage）的 lun/filesystem/namespace 指标
- 不修改 vstore 采集器已有的标签逻辑
- 不改变存储 REST API 的请求参数或 URL
- 不修改 Grafana dashboard JSON（后续独立更新）

## Integration Points

| Existing Module | Integration Method | Required Changes |
|-----------------|--------------------|------------------|
| provider/collectdef/defs/lun.go | LabelDef 声明 | ObjectLabels 和 PerfLabels 各新增 2 个 LabelDef |
| provider/collectdef/defs/filesystem.go | LabelDef 声明 | ObjectLabels 和 PerfLabels 各新增 2 个 LabelDef |
| provider/collectdef/transform.go | 新增 TransformFunc | VstoreIDWithDefault / VstoreNameWithDefault |
| provider/collectdef/mustregister.go | 重构 buildNameMapping | 返回 `map[string]map[string]string`，MergePerformance 签名变更 |
| provider/cmicore/collector_performance.go | MergePerformance 签名变更 | 从完整对象 data 合并所有字段到性能 mapData |
| server/prometheus-exporter/collector/pv_collector.go | pvLabelSlice 拆分 + pvLabelParseMap + getPVLabelSlice | 拆分为 pvLabelSliceBase（不含 vstore）和 pvLabelSliceCentralized（含 vstore）；新增 getPVLabelSlice(backendName) 按存储类型动态选择；pvObjectMetricsLabelMap/pvPrometheusMetricsLabelMap 改为构建函数 buildPVObjectMetricsLabelMap/buildPVPrometheusMetricsLabelMap |
| server/prometheus-exporter/metricscache/merge_pv_metrics.go | 确认 merge 传递 | 当前 merge 遍历 all key→value，vstore 字段自动传递，无需改动 |

---

## Class Diagrams

### 核心类与标签解析结构

```mermaid
classDiagram
    class ObjectDef {
        +CollectType string
        +ObjectLabels []LabelDef
        +PerfLabels []LabelDef
        +Perf PerfDef
        +CollectMode CollectMode
    }

    class LabelDef {
        +Name string
        +SourceKey string
        +Transform TransformFunc
    }

    class TransformFunc {
        <<function>>
    }

    class DefCollector {
        -def ObjectDef
        +collectObjectMetrics()
        +collectPerformanceMetrics()
        +resolveLabelValues()
    }

    class PVCollector {
        -BaseCollector
    }

    class MergePerformance {
        <<function>>
    }

    class buildNameMapping {
        <<function>>
    }

    ObjectDef --> LabelDef: ObjectLabels/PerfLabels
    LabelDef --> TransformFunc: optional
    DefCollector --> ObjectDef: reads labels
    DefCollector --> LabelDef: resolveLabelValues
    PVCollector ..> LabelDef: pvLabelParseMap (separate path)
    buildNameMapping --> MergePerformance: provides object data
```

### TransformFunc 新增

```mermaid
classDiagram
    class TransformFunc {
        <<function>>
        +call(data map[string]string) string
    }

    class VstoreIDWithDefault {
        <<function>>
    }

    class VstoreNameWithDefault {
        <<function>>
    }

    class SectorsToGBOf {
        <<function>>
    }

    TransformFunc <|-- VstoreIDWithDefault
    TransformFunc <|-- VstoreNameWithDefault
    TransformFunc <|-- SectorsToGBOf

    VstoreIDWithDefault: data["vstoreId"] or "0"
    VstoreNameWithDefault: data["vstoreName"] or "System_vStore"
```

## Sequence Diagrams

### LUN/Filesystem 对象指标采集（含 vstore 标签）

```mermaid
sequenceDiagram
    actor User
    participant ES as ExporterHandler
    participant DC as DefCollector
    participant CC as CentralizedClient
    participant Storage as OceanStor REST API

    User ->> ES: GET /object/{backend}?lun
    ES ->> DC: Collect()
    DC ->> CC: GetPageByUrlKey("GetLuns")
    CC ->> Storage: GET /lun?range=[0-100]
    Storage -->> CC: [{ID, NAME, CAPACITY, vstoreId, vstoreName, ...}]
    CC -->> DC: []map[string]interface{}
    DC ->> DC: ConvertMapToResponse → Detail.Data{ID, NAME, vstoreId, vstoreName, ...}
    DC ->> DC: resolveLabelValues(ObjectLabels, data)
    Note over DC: vstore_id ← VstoreIDWithDefault(data)<br/>vstore_name ← VstoreNameWithDefault(data)
    DC -->> ES: Prometheus metrics with vstore_id, vstore_name
    ES -->> User: 200 OK
```

### LUN/Filesystem 性能指标采集（含 vstore 标签）

```mermaid
sequenceDiagram
    actor User
    participant ES as ExporterHandler
    participant DC as DefCollector
    participant CC as CentralizedClient
    participant Storage as OceanStor REST API

    User ->> ES: GET /performance/{backend}?lun=total_iops
    ES ->> DC: Collect()
    DC ->> CC: QueryPerformanceData(typeID=11, indicators)
    CC ->> Storage: GET /performance_data?object_type=11
    Storage -->> CC: [{ObjectId, Indicators, Values}]
    CC -->> DC: []map[string]interface{}

    DC ->> CC: getObjectNameMapping (pageQuery "GetLuns")
    CC ->> Storage: GET /lun?range=[0-100]
    Storage -->> CC: [{ID, NAME, vstoreId, vstoreName, ...}]
    CC -->> DC: []map[string]interface{}
    DC ->> DC: buildNameMapping → map[ObjectId]map[string]string
    Note over DC: {ID: {NAME, vstoreId, vstoreName, ...}}
    DC ->> DC: MergePerformance(performances, objectDataMapping, req)
    Note over DC: mapData ← objectDataMapping[ObjectId] all fields<br/>+ ObjectName + ObjectId + indicator values
    DC ->> DC: resolveLabelValues(PerfLabels, mapData)
    Note over DC: vstore_id ← VstoreIDWithDefault(mapData)<br/>vstore_name ← VstoreNameWithDefault(mapData)
    DC -->> ES: Prometheus metrics with vstore_id, vstore_name
    ES -->> User: 200 OK
```

### PV 指标采集（含 vstore 标签）

```mermaid
sequenceDiagram
    actor User
    participant ES as ExporterHandler
    participant PVC as PVCollector
    participant MC as MetricsDataCache
    participant K8s as K8s API
    participant Storage as OceanStor REST API

    User ->> ES: GET /object/{backend}?pv
    ES ->> PVC: Collect()

    Note over MC: PV data already cached:<br/>{pvName, pvcName, sbcName, storageName}
    Note over MC: LUN/FS data already cached:<br/>{ID, NAME, CAPACITY, vstoreId, vstoreName, ...}

    PVC ->> MC: mergeKubePVAndStorageInfo()
    Note over PVC: match by storageName == NAME<br/>merge all fields: PV data + storage data
    Note over PVC: result Detail.Data includes:<br/>pvName, pvcName, ID, vstoreId, vstoreName, ...
    PVC ->> PVC: resolveLabelValues(pvLabelParseMap, data)
    Note over PVC: vstore_id ← parseStorageData("vstoreId", data)<br/>vstore_name ← parseStorageData("vstoreName", data)
    PVC -->> ES: Prometheus metrics with vstore_id, vstore_name
    ES -->> User: 200 OK
```

## Activity Diagrams

### 对象指标 vstore 标签解析流程

```mermaid
graph TB
    A[Storage REST API 返回] --> B[ConvertMapToResponse]
    B --> C[Detail.Data map[string]string]
    C --> D{vstoreId 字段存在?}
    D -->|Yes| E[vstore_id = data vstoreId]
    D -->|No| F[vstore_id = 0 默认值]
    E --> G{vstoreName 字段存在?}
    F --> G
    G -->|Yes| H[vstore_name = data vstoreName]
    G -->|No| I[vstore_name = System_vStore 默认值]
    H --> J[输出 Prometheus 指标]
    I --> J
```

### 性能指标 vstore 关联流程

```mermaid
graph TB
    A[QueryPerformanceData] --> B[原始性能数据 list]
    B --> C[getObjectNameMapping]
    C --> D[pageQuery 对象列表]
    D --> E[buildNameMapping]
    E --> F[objectDataMapping: id → 完整对象data]
    F --> G[MergePerformance]
    G --> H{ObjectId in mapping?}
    H -->|Yes| I[合并对象所有字段到 mapData]
    H -->|No| J[跳过该性能记录]
    I --> K[mapData 含 vstoreId vstoreName]
    K --> L[resolveLabelValues PerfLabels]
    L --> M{vstore 字段存在?}
    M -->|Yes| N[使用实际值]
    M -->|No| O[使用默认值]
    N --> P[输出性能指标]
    O --> P
```

## Decisions

### D1: 完整对象数据透传 vs VstoreKeys 声明 vs VstoreMappingFunc

**决策**：采用完整对象数据透传方案

**理由**：
- `buildNameMapping` 已查询完整对象列表（含所有字段），当前只提取 NAME 丢弃其余字段
- 改为返回 `map[string]map[string]string`（id → 完整对象 data），MergePerformance 将所有字段合并到性能 mapData
- vstore 字段名由各 ObjectDef 的 `PerfLabels[].SourceKey` 声明，公共逻辑不感知任何存储类型特有字段
- 集中式声明 `SourceKey:"vstoreId"`，分布式未来声明不同 SourceKey，完全隔离
- 额外优势：性能指标未来可访问原始对象的任意字段，扩展性更好

**备选方案**：
- VstoreKeys 声明：ObjectDef 新增 VstoreKeys 结构，buildNameMapping 按声明提取特定字段。专用于 vstore 但灵活性低
- VstoreMappingFunc：各存储类型自定义 vstore 映射函数。完全隔离但复杂度过高

### D2: 默认值通过 TransformFunc 实现

**决策**：在 LabelDef.Transform 中设置 VstoreIDWithDefault/VstoreNameWithDefault

**理由**：
- DefCollector.resolveLabelValues 已支持 Transform 优先于 SourceKey
- 对象指标的 Transform 直接作用于原始 API 返回数据
- 性能指标的 Transform 作用于 MergePerformance 合并后的 mapData（已含原始对象字段）
- 复用已有 `DefaultVstoreID`/`DefaultVstoreName` 常量

**备选方案**：在 ConvertMapToResponse 阶段填默认值 — 但会污染原始数据，影响 PV merge 路径

### D3: PV 路径默认值通过 parse 函数包装实现

**决策**：PV 路径不使用 LabelDef.Transform（PVCollector 是命令式），而是在 pvLabelParseMap 中新增 parseVstoreID/parseVstoreName 函数处理默认值

**理由**：
- PVCollector 通过 `parseRelation` 解析标签，机制不同于 DefCollector
- 需要独立的 parse 函数来处理 V3/V5 不返回 vstore 字段的场景
- merge 阶段 vstore 字段自动从 storage 侧 data 传递到 PV data，无需改 merge 逻辑

### D4: MergePerformance 签名变更为 BREAKING

**决策**：将 `nameMapping map[string]string` 改为 `objectDataMapping map[string]map[string]string`

**理由**：
- 内部 API，仅 mustregister.go 中的 generatePerformanceHandler 调用
- 签名变更后所有调用方同步适配
- 无外部消费者，不影响 API 兼容性

### D5: PV 标签集按存储类型动态选择（构建期决策）

**决策**：将单一 `pvLabelSlice` 拆分为 `pvLabelSliceBase`（不含 vstore 标签）和 `pvLabelSliceCentralized`（含 vstore 标签），在采集器构建期通过 `getPVLabelSlice(backendName)` 按后端存储类型选择对应标签集。

**理由**：
- Prometheus `prometheus.NewDesc` 在描述符构建时锁定标签名集合，同一 Desc 的标签集不能在 scrape 期动态变化
- 分布式存储（FusionStorage）无 vstore 概念，若 PV 指标携带 vstore 标签则仅会产生无意义的默认值（"0"/"System_vStore"），增加标签基数且无实际运维价值
- 同一后端的所有 PV 属于同一种存储类型，因此在构建期按后端类型选择标签集是安全的
- 采集器构建函数签名已包含 `backendName`，可通过 `clientSet.GetExporterClientSet().Core.GetStorageType(backendName)` 查询存储类型，无需改签名
- 降级策略：当存储类型查询失败或 clientSet 不可用时，默认返回 `pvLabelSliceCentralized`（含 vstore 标签），保持与旧版本行为一致，减少兼容性风险
- 静态 `pvObjectMetricsLabelMap`/`pvPrometheusMetricsLabelMap` 改为构建函数 `buildPVObjectMetricsLabelMap(labelSlice)`/`buildPVPrometheusMetricsLabelMap(labelSlice)`，在构建时传入动态选择的标签集

**备选方案**：
- 保持单一 `pvLabelSlice` 含 vstore 标签，分布式 PV 使用默认值 — 但会引入无意义标签，与 proposal 中"分布式存储标签逻辑保持隔离"的约束冲突
- 从 `pvLabelSlice` 移除 vstore 标签 — 但集中式存储 PV 需要 vstore 标签，无法满足需求

## Risks / Trade-offs

- **[MergePerformance 签名变更影响测试]** → 所有调用 MergePerformance 的测试需适配新签名，通过 gomonkey mock 时参数类型变更
- **[性能 mapData 字段膨胀]** → 完整对象数据合并到 mapData 后字段增多，但均为 string 类型，内存开销可忽略
- **[V3/V5 vstore 标签值全为默认值]** → V3/V5 存储所有 lun/fs/pv 的 vstore_id 均为 "0"，可能造成 Prometheus 指标标签基数问题 → 但 "0" 是固定值，不会增加基数
- **[PV merge 依赖 storage 侧 data 含 vstore 字段]** → 若 storage 侧 API 未返回 vstore 字段（V3/V5），merge 后 PV data 中也无此字段 → PV parse 函数处理默认值兜底

## Migration Plan

1. 先改 `MergePerformance` 签名和 `buildNameMapping` 返回类型，适配所有调用方和测试
2. 在 `transform.go` 新增 VstoreIDWithDefault / VstoreNameWithDefault
3. 在 `defs/lun.go` 和 `defs/filesystem.go` 的 ObjectLabels/PerfLabels 新增 vstore 标签
4. 在 `pv_collector.go` 的 pvLabelSlice/pvLabelParseMap/各 metricsLabelMap 新增 vstore 标签
5. 运行 `go build ./...` 确认编译通过
6. 运行 `go test ./...` 确认所有测试通过
7. 回滚策略：git revert 即可，无数据迁移

## Open Questions

| Question | Priority | Status |
|----------|----------|---------|
| OceanStor V3/V5 的 lun/filesystem API 是否完全不返回 vstore 相关字段？ | Medium | Pending（已按不返回处理，有默认值兜底） |
| PV 性能指标简写（如 `lun` 展开）是否也需要 vstore 标签？ | Low | Resolved（是，所有 PV 指标统一加） |
