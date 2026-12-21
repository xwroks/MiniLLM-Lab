# AI股灵项目规则

## 表格数字列排序（项目全局强制）

1. 所有页面的数据表格排序统一由 `cmd/web/ui_kit.go` 中的共享 `uiKitJS` 实现，页面模板通过 `{{UIKIT_JS}}` 自动继承；禁止在单个页面手写排序脚本或重复实现排序逻辑。
2. 仅数量、金额、百分比、时间/日期、评分、涨跌幅、换手、PE、延迟等数字表达列可点击排序。
3. 代码、名称、角色、板块、状态、方向、类型、理由、风险、原因、备注、说明、来源、用户、账号等文本列不得绑定排序，不得显示 `⇅`、手形光标或 `aria-sort`。
4. `操作/管理/Action` 列和空表头始终不参与排序。
5. 列类型统一由 `uiKitJS` 的 `numericLike` 与 `isNumericColumn` 判定：按列抽样、以数字/日期表达为准；新增表格不得通过页面配置绕过该判定。
6. 数字列首次点击降序、再次点击反向；`#/排名/序号/名次` 首次点击升序。排序状态写入 `sessionStorage`，表格重渲染和页面刷新后保持。
7. 后续新增或修改页面若引入数字字段，必须继续复用共享 `uiKitJS`，并用真实浏览器验证数字列可排序、文本列不可排序。
8. UI 规范和自动化检查同步维护在 `docs/UI_STYLE_GUIDE.md` 第 5 节及 `cmd/web/ui_style_test.go`。

## 会员删除与数据保留（项目全局强制）

1. 会员删除默认走“注销（软删除）”：`users.status='deleted'`，保留 30 天回收期；注销与恢复都必须递增 `token_version` 并撤销该用户全部玩家端/管理端会话。
2. 注销必须在同一事务内撤销待成交挂单、清空冻结资金/股份、写入当天最终资产快照（当天无快照时）、将 `auto_runtime` 置为 `disarmed`，并调用 `stopUserAutomation` 停止运行中的 AI 调度。
3. 注销账号不得出现在会员列表、运营/交易/AI 当前统计、市场用户口径中；`ListMembers`、`CountMembers` 默认排除 `status='deleted'`，需要全量时使用 `ListMembersAll`。
4. 彻底清除是独立高危动作：要求管理员密码、完整用户名确认和原因；事务内清理全部个人业务表与 `ledger` 账本快照（含榜单行），保留 `audit_logs` 和最小化 `user_deletions` 墓碑，不保留可识别用户名。
5. 彻底清除后必须按原 `rank` 顺序重排受影响日期的榜单名次；不得留空号。
6. 新增带 `user_id` 的表必须登记到 `pkg/store/user_delete_store.go` 的 `userDeleteTables` 或 `userPreservedTables`；`TestUserDeleteTableCoverage` 会阻断漏登记。
7. 管理端用户管理页的删除入口必须复用共享确认弹窗/按钮/输入框规范：注销需原因+用户名确认；彻底清除额外需管理员密码；不得使用浏览器原生 `prompt` 作为唯一确认方式。
8. 删除功能属于 DB/API 变更，测试至少覆盖 `pkg/store` 删除事务与 `cmd/web` 编译；上线前备份 `data/aiguling.db` 并验证迁移后的回收站、恢复、统计口径。

