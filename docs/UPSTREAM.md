# one-api-next 项目基线与来源说明

**项目定位：one-api-next 是一个企业级 AI API 网关（Go + Vue 3），由 one-api-next 项目独立维护与开发。**

本文件记录 one-api-next 的技术底座、许可与来源构成，便于使用者追溯代码出处。

## 1. 技术底座（Baseline）

| 项 | 值 |
|---|---|
| 技术底座 | modelbus/one-api-pro |
| 底座提交 | `b4369989ae59c2c2f901df3d6aed212f7415d821` |
| 底座版本 | 0.0.25 |
| 底座分支 | master |
| 本仓库切换提交 | `a0f8603`（保留原 Git 历史，不重写提交历史） |
| Go module | `github.com/perryles/one-api-next` |
| 许可 | MIT |

> 本次为源代码基线切换，未连接或迁移生产数据库；已有数据库部署应先备份并验证升级路径。
> 当前状态详见 [BASELINE.md](BASELINE.md)。

## 2. 许可

- 本项目以 MIT 协议发布，根目录 [LICENSE](../LICENSE) 即许可原文，保持不变。
- 并入本仓库的第三方来源逐项声明见 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)。

## 3. 来源构成

- 核心架构、渠道适配器、前端主题、计费模型：本项目当前技术底座。
- 本项目增量修改：one-api-next 贡献者，同样以 MIT 发布。
- 价格数据来源：各厂商官方定价页 + [models.dev](https://models.dev) 开放数据集（抓取时间 2026-10-31）。

## 4. 变更记录

（后续每批修改持续追加于下表）

| 日期 | 类型 | 范围 | 说明 |
|---|---|---|---|
| 2026-10-31 | docs | `README.md`、`VERSION`、`docs/UPSTREAM.md` | 建立项目定位与版本号 |
| 2026-10-31 | feat/billing | `relay/billing/ratio/model.go` | 模型价格表（ModelRatio / CompletionRatio）全量更新至 2026-10 官方牌价，覆盖 2025-2026 新模型 |
| 2026-10-31 | fix | `model/option.go`、`relay/billing/ratio/model.go` | CompletionRatio 支持存量库增量合并 |
| 2026-10-31 | feat/billing | `relay/billing/ratio/context_tiers.go`、`relay/controller/{text,helper}.go`、`model/option.go` | 上下文分档计价（默认关闭，运营设置 `ContextPriceTiers` JSON） |
| 2026-10-31 | feat/billing | `relay/billing/ratio/model.go`、`relay/controller/{text,audio,image,helper}.go`、`common/config/config.go` | 未知倍率模型拒绝计费（`GetModelRatioWithKnown`，`REJECT_UNKNOWN_MODEL_RATIO` 默认 true） |
| 2026-10-31 | chore | `go.mod` / `go.sum`、`.github/workflows/*` | Go 依赖全量升级，CI 同步；修复 go1.24+ vet 的非常量格式串问题 |
| 2026-10-31 | feat/router | `channelrouter/`、`relay/interceptor/`、`relay/errcode/`、`controller/relay.go`、`middleware/distributor.go`、`model/{channel,cache}.go`、`common/{config,ctxkey}` | 路由与韧性子系统：粘性会话/失败冷却/并发上限/RPM/错误拦截链/兜底渠道/指定渠道权限校验 |
| 2026-10-31 | docs | `CONTRIBUTING.md`、`SECURITY.md`、`.github/ISSUE_TEMPLATE/config.yml`、`README.md`、`THIRD_PARTY_NOTICES.md` | 贡献指南、安全报告政策、第三方来源声明 |

## 5. 技术底座说明

- 当前直接技术底座：modelbus/one-api-pro，精确提交 `b4369989ae59c2c2f901df3d6aed212f7415d821`，版本 0.0.25。
- 本仓库切换提交：`a0f8603`，保留原 Git 历史；Go module 改为 `github.com/perryles/one-api-next`。
- 底座的贡献、安全、来源文档恢复保留，开发步骤按 Vue 和当前计费体系更新。
- 历史静态价格更新、上下文分档等实现没有直接覆盖新的数据库计费体系；其旧记录仅用于追溯。
