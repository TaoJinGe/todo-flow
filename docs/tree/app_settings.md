# TREE_MAP · app/settings

> 覆盖 `app/settings/`：设置项权威 schema。修改影响设置键、默认值与跨设备同步范围。

app/settings/schema.go —— 设置键/类型/默认值/scope/分类的权威清单，前端经 Schema() 读取（影响设置中心与默认值，改动需同步前端）（关联 FLOW_ID：SETTINGS_SAVE_001）