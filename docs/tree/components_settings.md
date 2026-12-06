# TREE_MAP · frontend/src/components/settings

> 覆盖设置中心控件与面板。修改影响设置页全部交互与同步/更新/备份操作。

frontend/src/components/settings/catalog.ts —— 设置分区顺序、图标与可搜索条目目录（影响设置导航与搜索）（关联 FLOW_ID：SETTINGS_SEARCH_001）
frontend/src/components/settings/settingsFormat.ts —— 设置值展示格式化（影响设置项摘要文案）
frontend/src/components/settings/useSettingControls.ts —— 设置控件通用逻辑：读值、写入、重置与禁用（影响所有设置控件）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_RESET_001）
frontend/src/components/settings/SectionShell.vue —— 设置分区外框与标题（影响每个设置分区布局）
frontend/src/components/settings/GroupHead.vue —— 设置分组小标题（影响设置分区内部结构）
frontend/src/components/settings/SettingRow.vue —— 单条设置行：标题、说明与控件插槽（影响全部设置项）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingsSearch.vue —— 设置搜索框与结果定位（影响设置查找）（关联 FLOW_ID：SETTINGS_SEARCH_001）
frontend/src/components/settings/SettingToggle.vue —— 布尔开关控件（影响开关类设置写入）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingSelect.vue —— 下拉选择控件与选项映射（影响枚举类设置）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingMulti.vue —— 多选控件（影响多值设置）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingNumber.vue —— 数字输入控件与范围校验（影响数值设置）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingText.vue —— 文本输入控件（影响文本设置）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/SettingColor.vue —— 颜色选择控件（影响强调色等设置）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/CardFieldsEditor.vue —— 任务卡显示字段多选编辑（影响卡片信息密度）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/WorkdaysEditor.vue —— 工作日选择编辑（影响工作日统计口径）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/components/settings/ShortcutRecorder.vue —— 快捷键录制与合法性校验（影响全局快捷键设置）（关联 FLOW_ID：SHORTCUT_REGISTER_001）
frontend/src/components/settings/InfoGrid.vue —— 关于页键值信息网格（影响版本与环境展示）
frontend/src/components/settings/BackupList.vue —— 备份文件列表与恢复/删除操作（影响备份管理）（关联 FLOW_ID：BACKUP_RESTORE_001、BACKUP_VERIFY_001）
frontend/src/components/settings/DataMaintenance.vue —— 数据维护：完整性检查、缓存清理与诊断导出（影响数据安全操作）（关联 FLOW_ID：DATA_INTEGRITY_001、DATA_DIAGNOSTICS_001、DATA_CACHE_CLEAR_001）
frontend/src/components/settings/DataTransferPanel.vue —— 导入导出入口与格式选择（影响数据迁移）（关联 FLOW_ID：EXPORT_JSON_001、IMPORT_JSON_001）
frontend/src/components/settings/ImportPreviewModal.vue —— 导入预览与确认弹窗（影响导入落地）（关联 FLOW_ID：IMPORT_JSON_001、IMPORT_CSV_001、IMPORT_ICS_001）
frontend/src/components/settings/SyncAccountForm.vue —— 同步账号登录/注册表单（影响同步认证）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_REGISTER_001、SYNC_TEST_001）
frontend/src/components/settings/SyncDeviceList.vue —— 同步设备列表与吊销操作（影响设备管理）（关联 FLOW_ID：SYNC_DEVICES_001、DEVICE_REVOKE_001）
frontend/src/components/settings/SyncStatusPanel.vue —— 同步状态、上次时间与立即同步（影响同步操作）（关联 FLOW_ID：SYNC_NOW_001、SYNC_AUTOSYNC_001）
frontend/src/components/settings/UpdateReleasePanel.vue —— 版本检查、下载进度与安装入口（影响自动更新操作）（关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_DOWNLOAD_001、UPDATE_INSTALL_001、UPDATE_SIGNATURE_001）