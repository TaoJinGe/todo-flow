# TREE_MAP · frontend/src/views/settings

> 覆盖设置中心各分区页面。修改影响设置项分组、控件与保存行为。

frontend/src/views/settings/SettingsView.vue —— 设置页容器：分区导航、搜索与 /settings/:section 路由映射（影响设置中心入口）（关联 FLOW_ID：SETTINGS_SEARCH_001）
frontend/src/views/settings/SettingsGeneral.vue —— 通用设置：语言、单实例、默认页面与恢复上次位置（影响启动与语言）（关联 FLOW_ID：SETTINGS_SAVE_001、SETTINGS_LANGUAGE_001）
frontend/src/views/settings/SettingsLaunch.vue —— 启动设置：开机自启、启动模式与初始窗口（影响启动行为）（关联 FLOW_ID：SETTINGS_SAVE_001、AUTOSTART_001）
frontend/src/views/settings/SettingsWindow.vue —— 窗口设置：关闭/最小化行为、置顶与位置尺寸记忆（影响窗口行为）（关联 FLOW_ID：WINDOW_CLOSE_001、WINDOW_HIDE_001、SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsShortcuts.vue —— 快捷键设置：全局与内部快捷键录制（影响快捷键可用性）（关联 FLOW_ID：SHORTCUT_REGISTER_001、SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsAppearance.vue —— 外观设置：主题、强调色、字号、缩放与密度（影响全站视觉）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsTasks.vue —— 任务设置：默认视图、显示已完成、卡片字段与删除确认（影响任务展示）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsDateTime.vue —— 日期时间设置：周起始、时间格式与工作日（影响日期展示）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsNotifications.vue —— 通知设置：提醒、摘要、免打扰与提示音（影响提醒触达）（关联 FLOW_ID：SETTINGS_SAVE_001、NOTIFY_TEST_001）
frontend/src/views/settings/SettingsFocus.vue —— 专注设置：时长、休息与自动开始（影响专注流程）（关联 FLOW_ID：SETTINGS_SAVE_001）
frontend/src/views/settings/SettingsSync.vue —— 同步设置：账号、服务器、间隔、设备与状态（影响多端同步）（关联 FLOW_ID：SYNC_LOGIN_001、SYNC_NOW_001、SYNC_DEVICES_001）
frontend/src/views/settings/SettingsData.vue —— 数据设置：备份、恢复、导入导出与维护（影响数据安全）（关联 FLOW_ID：BACKUP_CREATE_001、BACKUP_RESTORE_001、EXPORT_JSON_001、IMPORT_JSON_001）
frontend/src/views/settings/SettingsUpdate.vue —— 更新设置：自动检查、渠道与手动更新（影响自动更新）（关联 FLOW_ID：UPDATE_CHECK_001、UPDATE_AUTO_001）
frontend/src/views/settings/SettingsAbout.vue —— 关于页：版本、许可、数据目录与诊断信息（影响关于信息展示）（关联 FLOW_ID：ABOUT_INFO_001、ABOUT_LINK_001、UPDATE_RELEASES_001）