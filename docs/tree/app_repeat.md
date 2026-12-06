# TREE_MAP · app/repeat

> 覆盖 `app/repeat/`：重复任务规则解析与下次日期计算。修改影响重复任务生成。

app/repeat/repeat.go —— 解析 JSON 重复规则（daily/weekday/weekly/monthly/yearly）并计算下次日期（影响重复任务）（关联 FLOW_ID：TASK_REPEAT_001）
app/repeat/repeat_test.go —— 重复规则边界测试：周末跳过、月末夹取、闰年与 until 终止（影响回归保护）