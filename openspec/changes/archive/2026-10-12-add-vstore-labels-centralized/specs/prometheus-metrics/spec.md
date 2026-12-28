## MODIFIED Requirements

### Requirement: LUN 指标

系统 SHALL 收集并导出 `lun` 采集器类型的对象和性能指标，前缀为 `huawei_storage_lun_`：

**对象指标：**

| 指标名称 | 描述 | 标签 |
|---|---|---|
| `capacity` | LUN 容量 (GB) | endpoint, id, name, object, vstore_id, vstore_name |
| `capacity_usage` | LUN 容量使用率 (%) | endpoint, id, name, object, vstore_id, vstore_name |

**性能指标：** 与控制器相同的指标集，标签为 endpoint, id, name, object, vstore_id, vstore_name。

LUN 采集 MUST 使用分页模式进行大规模 LUN 查询。

当存储 API 返回的 LUN 数据中包含 `vstoreId` 和 `vstoreName` 字段时，系统 SHALL 将其分别映射为 `vstore_id` 和 `vstore_name` 标签。当存储 API 未返回这两个字段时（如 OceanStor V3/V5），系统 SHALL 使用默认值 `"0"` 作为 `vstore_id`，`"System_vStore"` 作为 `vstore_name`。

性能指标通过对象数据映射获取 vstore 信息：系统在采集性能数据时 SHALL 同时查询 LUN 对象列表，将每个 LUN 的完整对象数据（含 vstore 字段）按 ObjectId 映射并合并到性能指标数据中，使性能指标的 vstore 标签与对应 LUN 对象的 vstore 标签保持一致。

#### Scenario: 用户采集 LUN 对象指标
- **WHEN** 运维人员发送 GET 请求到 `/object/{backendName}?lun`
- **THEN** 系统 SHALL 返回每个 LUN 的 `huawei_storage_lun_capacity` 和 `huawei_storage_lun_capacity_usage` 指标，包含 `vstore_id` 和 `vstore_name` 标签

#### Scenario: 用户采集 LUN 性能指标
- **WHEN** 运维人员发送 GET 请求到 `/performance/{backendName}?lun=total_iops,read_iops`
- **THEN** 系统 SHALL 返回每个 LUN 的指定性能指标，包含 `vstore_id` 和 `vstore_name` 标签，标签值与该 LUN 对象指标中的 vstore 标签值一致

#### Scenario: V6 存储 LUN 指标包含实际 vstore 值
- **WHEN** OceanStor V6 存储的 LUN API 返回数据中包含 `vstoreId` 为 `"1"`、`vstoreName` 为 `"tenant_a"`
- **THEN** 系统 SHALL 输出 LUN 指标的 `vstore_id` 标签值为 `"1"`，`vstore_name` 标签值为 `"tenant_a"`

#### Scenario: V3/V5 存储 LUN 指标使用默认 vstore 值
- **WHEN** OceanStor V3 或 V5 存储的 LUN API 返回数据中不包含 `vstoreId` 和 `vstoreName` 字段
- **THEN** 系统 SHALL 输出 LUN 指标的 `vstore_id` 标签值为 `"0"`，`vstore_name` 标签值为 `"System_vStore"`

---

### Requirement: 文件系统指标

系统 SHALL 收集并导出 `filesystem` 采集器类型的对象和性能指标，前缀为 `huawei_storage_filesystem_`：

**对象指标：**

| 指标名称 | 描述 | 标签 |
|---|---|---|
| `capacity` | 文件系统容量 (GB) | endpoint, id, name, object, vstore_id, vstore_name |
| `capacity_usage` | 文件系统容量使用率 (%) | endpoint, id, name, object, vstore_id, vstore_name |
| `snapshot_used_capacity` | 文件系统快照已用容量 (GB) | endpoint, id, name, object, vstore_id, vstore_name |

**性能指标：** 与控制器相同的指标集，标签为 endpoint, id, name, object, vstore_id, vstore_name。

文件系统采集 MUST 使用分页模式进行大规模文件系统查询。

当存储 API 返回的文件系统数据中包含 `vstoreId` 和 `vstoreName` 字段时，系统 SHALL 将其分别映射为 `vstore_id` 和 `vstore_name` 标签。当存储 API 未返回这两个字段时（如 OceanStor V3/V5），系统 SHALL 使用默认值 `"0"` 作为 `vstore_id`，`"System_vStore"` 作为 `vstore_name`。

性能指标通过对象数据映射获取 vstore 信息：系统在采集性能数据时 SHALL 同时查询文件系统对象列表，将每个文件系统的完整对象数据（含 vstore 字段）按 ObjectId 映射并合并到性能指标数据中，使性能指标的 vstore 标签与对应文件系统对象的 vstore 标签保持一致。

#### Scenario: 用户采集文件系统对象指标
- **WHEN** 运维人员发送 GET 请求到 `/object/{backendName}?filesystem`
- **THEN** 系统 SHALL 返回每个文件系统的 capacity、capacity_usage 和 snapshot_used_capacity 指标，包含 `vstore_id` 和 `vstore_name` 标签

#### Scenario: 用户采集文件系统性能指标
- **WHEN** 运维人员发送 GET 请求到 `/performance/{backendName}?filesystem=total_iops,total_bandwidth`
- **THEN** 系统 SHALL 返回每个文件系统的指定性能指标，包含 `vstore_id` 和 `vstore_name` 标签，标签值与该文件系统对象指标中的 vstore 标签值一致

#### Scenario: V6 存储文件系统指标包含实际 vstore 值
- **WHEN** OceanStor V6 存储的文件系统 API 返回数据中包含 `vstoreId` 为 `"2"`、`vstoreName` 为 `"tenant_b"`
- **THEN** 系统 SHALL 输出文件系统指标的 `vstore_id` 标签值为 `"2"`，`vstore_name` 标签值为 `"tenant_b"`

#### Scenario: V3/V5 存储文件系统指标使用默认 vstore 值
- **WHEN** OceanStor V3 或 V5 存储的文件系统 API 返回数据中不包含 `vstoreId` 和 `vstoreName` 字段
- **THEN** 系统 SHALL 输出文件系统指标的 `vstore_id` 标签值为 `"0"`，`vstore_name` 标签值为 `"System_vStore"`

---

### Requirement: PV 指标

系统 SHALL 收集并导出 `pv` 采集器类型的对象和性能指标，前缀为 `huawei_storage_pv_`。PV 指标的标签集按后端存储类型动态选择：集中式存储（OceanStor）使用包含 vstore 标签的标签集，分布式存储（FusionStorage）使用不含 vstore 标签的基础标签集。系统在采集器构建期通过 `getPVLabelSlice(backendName)` 查询后端存储类型并选择对应标签集；当存储类型查询失败时，SHALL 降级使用含 vstore 标签的标签集以保持向后兼容。

**对象指标（集中式存储 — OceanStor）：**

| 指标名称 | 描述 | 标签 |
|---|---|---|
| `capacity` | PV 容量 (GB) | backend, pv_name, pvc_name, object, storage_volume_type, storage_volume_id, storage_volume_name, vstore_id, vstore_name |
| `capacity_usage` | PV 容量使用率 (%) | backend, pv_name, pvc_name, object, storage_volume_type, storage_volume_id, storage_volume_name, vstore_id, vstore_name |

**对象指标（分布式存储 — FusionStorage）：**

| 指标名称 | 描述 | 标签 |
|---|---|---|
| `capacity` | PV 容量 (GB) | backend, pv_name, pvc_name, object, storage_volume_type, storage_volume_id, storage_volume_name |
| `capacity_usage` | PV 容量使用率 (%) | backend, pv_name, pvc_name, object, storage_volume_type, storage_volume_id, storage_volume_name |

**性能指标（LUN 类型 PV）：**

| 指标名称 | 描述 |
|---|---|
| `lun_total_bandwidth` | 总带宽 (MB/s) |
| `lun_pv_lun_total_iops` | 总 IOPS (IO/s) |
| `lun_avg_io_response_time` | 平均 IO 响应时间 (us) |

**性能指标（文件系统类型 PV）：**

| 指标名称 | 描述 |
|---|---|
| `filesystem_ops` | 每秒操作数 |
| `filesystem_avg_read_ops_response_time` | 平均读 OPS 响应时间 (us) |
| `filesystem_avg_write_ops_response_time` | 平均写 OPS 响应时间 (us) |

集中式存储（OceanStor）的 PV 对象指标和性能指标 SHALL 包含 `vstore_id` 和 `vstore_name` 标签。PV 指标通过关联 Kubernetes PersistentVolume 信息与底层存储 LUN 或文件系统数据生成，vstore 标签值来源于底层存储对象的 vstore 字段。当底层存储对象未返回 vstore 字段时（如 OceanStor V3/V5），系统 SHALL 使用默认值 `"0"` 作为 `vstore_id`，`"System_vStore"` 作为 `vstore_name`。

分布式存储（FusionStorage）的 PV 对象指标和性能指标 SHALL NOT 包含 `vstore_id` 和 `vstore_name` 标签。分布式存储无 vstore 概念，引入 vstore 标签仅会产生无意义的默认值，增加标签基数且无实际运维价值。

#### Scenario: 用户采集集中式存储 PV 对象指标
- **WHEN** 运维人员发送 GET 请求到 `/object/{backendName}?pv`，且后端为集中式存储（OceanStor）
- **THEN** 系统 SHALL 返回 `huawei_storage_pv_capacity` 和 `huawei_storage_pv_capacity_usage` 指标及 PV 相关标签，包含 `vstore_id` 和 `vstore_name` 标签

#### Scenario: 用户采集 LUN 类型 PV 的性能指标
- **WHEN** 运维人员发送 GET 请求到 `/performance/{backendName}?pv=lun_total_bandwidth,lun_pv_lun_total_iops,lun_avg_io_response_time`
- **THEN** 系统 SHALL 返回 LUN 存储后端 PV 的性能指标；若后端为集中式存储则包含 `vstore_id` 和 `vstore_name` 标签，若后端为分布式存储则不含 vstore 标签

#### Scenario: 用户采集文件系统类型 PV 的性能指标
- **WHEN** 运维人员发送 GET 请求到 `/performance/{backendName}?pv=filesystem_ops,filesystem_avg_read_ops_response_time,filesystem_avg_write_ops_response_time`
- **THEN** 系统 SHALL 返回文件系统存储后端 PV 的性能指标；若后端为集中式存储则包含 `vstore_id` 和 `vstore_name` 标签，若后端为分布式存储则不含 vstore 标签

#### Scenario: 分布式存储 PV 指标不含 vstore 标签
- **WHEN** 运维人员发送 GET 请求到 `/object/{backendName}?pv`，且后端为分布式存储（FusionStorage）
- **THEN** 系统 SHALL 返回 `huawei_storage_pv_capacity` 和 `huawei_storage_pv_capacity_usage` 指标，标签集仅包含 backend, pv_name, pvc_name, object, storage_volume_type, storage_volume_id, storage_volume_name，SHALL NOT 包含 `vstore_id` 和 `vstore_name` 标签

#### Scenario: PV 无底层存储映射时静默跳过
- **WHEN** 运维人员采集 PV 指标时，某个 PV 的 VolumeHandle 无法在 StorageBackendClaim 列表中找到对应后端
- **THEN** 系统 SHALL 静默跳过该 PV，不输出其指标，其余 PV 指标正常返回

#### Scenario: PV 解析失败不影响其他 PV
- **WHEN** 运维人员采集 PV 指标时，某个 PV 不是 CSI 卷、驱动不匹配或 VolumeHandle 格式错误
- **THEN** 系统 SHALL 在 Debug 级别记录日志并跳过该 PV，其余 PV 指标正常返回

#### Scenario: PV 性能指标简写映射
- **WHEN** 运维人员使用简写指标名查询 PV 性能指标（如 `lun` 展开为指标 21/22/370，`filesystem` 展开为指标 182/524/525）
- **THEN** 系统 SHALL 将简写名映射为对应的存储性能指标编号进行查询

#### Scenario: 集中式存储 PV 指标从底层存储继承 vstore 标签
- **WHEN** 集中式存储后端的 PV 关联的底层 LUN 或文件系统数据中包含 `vstoreId` 为 `"1"`、`vstoreName` 为 `"tenant_a"`
- **THEN** 系统 SHALL 输出 PV 指标的 `vstore_id` 标签值为 `"1"`，`vstore_name` 标签值为 `"tenant_a"`，与底层存储对象的 vstore 标签值一致

#### Scenario: 集中式存储 PV 底层存储无 vstore 字段时使用默认值
- **WHEN** 集中式存储后端的 PV 关联的底层 LUN 或文件系统数据中不包含 `vstoreId` 和 `vstoreName` 字段（如 OceanStor V3/V5）
- **THEN** 系统 SHALL 输出 PV 指标的 `vstore_id` 标签值为 `"0"`，`vstore_name` 标签值为 `"System_vStore"`

#### Scenario: 存储类型查询失败时降级为集中式标签集
- **WHEN** 采集器构建时 `getPVLabelSlice(backendName)` 调用 `Core.GetStorageType(backendName)` 返回错误，或 `clientSet.GetExporterClientSet()` 返回 nil
- **THEN** 系统 SHALL 降级使用含 `vstore_id` 和 `vstore_name` 的标签集（`pvLabelSliceCentralized`），并记录 Warning 日志，保持与旧版本行为一致
