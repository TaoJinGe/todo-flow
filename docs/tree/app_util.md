# TREE_MAP · app/util

> 覆盖 `app/util/`：日期与本地时间口径工具。修改影响全项目日期字段。

app/util/dates.go —— 本地日期工具：今天/明天/加减天与合法性校验（影响日期口径）
app/util/safepath.go —— 安全路径拼接与 ID 校验（影响附件/备份路径安全）
app/util/safepath_test.go —— 路径穿越与非法 ID 单测（影响路径安全回归）
