# PICO OS 6 系统级 App Functions 清单（真机实测：14 包共 294 项）

> 采集来源：在 PICO Space Pro（`B3110`，PICO OS `6.3.0`，Android 16）真机上通过 `pico-cli app-function list --format json` 实测导出 `AppFunctionStaticMetadata` 并做全量脱敏整理。
> 共索引 **14 个系统/预装包、294 个静态 App Functions**（不含设备序列号或账号私有信息）。

## 1. 自动化命令与安全边界

### `pico-cli app-function` 内建高层子命令（推荐入口）
```bash
pico-cli app-function list --format json
pico-cli app-function system status --format json          # 只读：ROM/显示/电量/系统开关
pico-cli app-function system timeout off                   # 修改熄屏超时策略
pico-cli app-function view recenter                        # 视角回正（便于连续截图对齐）
pico-cli app-function screenshot                           # 系统级视图截屏
pico-cli app-function clipboard                            # 读取或写入系统剪贴板
pico-cli app-function input                                # 向聚焦输入框键入或粘贴文本
```

### 安全分级原则（Automation Guardrails）
- **只读/查询或视图打开**：可安全用于巡检与状态采集（如 `system_control.query_system_toggle_status`、`system_control.query_system_battery_status`、`system_update.query_current_system_version`、`vui.observe`）。
- **UI 导航/焦点切换 & 状态修改**：会改变前台窗口、音视频播放状态或系统开关，自动化脚本调用前应确认不会干扰 `PICO Connect`（`com.picovr.picostreamassistant`）串流或用户前景操作。
- **高危/不可逆或中断级**（必须人工确认，严禁无人值守批量触发）：
  - 电源与固件：`system_control.power_off`、`system_control.reboot`、`system_update.start_system_update`
  - 数据与历史清理：`system_control.delete_spatial_cloud_data`、`system_control.uninstall_app`、`file_manager.deleteItem`、`file_manager.emptyTrash`、`pico_browser.clear_browsing_data`、`pico_browser.delete_history_by_*`、`pico_browser.delete_bookmarks_by_keywords`
  - 外部提交与串流中断：`pico_feedback.submit`、`pico_store.buy`/`download`/`install`、`pico_connect.stop_streaming`、`system_control.close_all_application`

## 2. 按包名分布总览

| Package | 静态函数数量 | 主要职责领域 |
| :--- | :---: | :--- |
| `com.pico.assistant` | 104 | 系统控制（设置/媒体/空间/剪贴板/VUI 无障碍自动化） |
| `com.picoxr.browser` | 77 | PICO 浏览器多窗口、标签页、书签、下载与网页视频控制 |
| `com.picovr.store` | 31 | 应用商店详情、下载/安装状态机、心愿单与账户页导航 |
| `com.ss.android.picotv` | 18 | PicoTV 点播/直播搜索、倍速、2D 转 3D 与观影场景切换 |
| `com.picoxr.files` | 17 | 空间文件管理器目录导航、排序、新建与回收站管理 |
| `com.picoxr.videoplayer` | 11 | PICO 本地播放器播放控制、屏幕尺寸/仰角与场景切换 |
| `com.bytedance.os.feedback` | 7 | 系统问题反馈表单草稿填写与提交 |
| `com.picovr.picostreamassistant` | 7 | PICO Connect 串流会话、多屏增减与键鼠反向控制 |
| `com.picoxr.worldspace` | 7 | WorldSpace 空间窗口缩放、视距、FOV 定位与系统场景切换 |
| `com.ss.android.dreams` | 7 | 造梦空间（Dreams）播放、同款创作预填与收藏点赞 |
| `com.picovr.updatesystem` | 3 | 系统版本查询、新版检测与 OTA 更新触发 |
| `com.obric.cae` | 2 | 蓝牙外设连接与断开控制 |
| `com.picoxr.systemui` | 2 | 全局电源动作（关机 / 重启） |
| `com.picoxr.qrcode` | 1 | 控制中心扫码入口打开 |
| **合计** | **294** | **14 个系统/预装包** |

## 3. 全量函数索引（294 项）

> 参数列中带 `*` 表示 `isRequired=true`；`启用` 列为 `enabledByDefault` 真机默认值。

### `com.pico.assistant`（104 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `add` | `num1`*, `num2`* | Y | 状态修改/交互执行 | A function that adds two numbers. |
| `assistant.mute_pico_assistant_microphone` | - | Y | 状态修改/交互执行 | Mute the microphone uplink for the current PICO Assistant VS2T conversation while keeping the assistant visible and the conversation acti... |
| `assistant.set_pico_assistant_perception_mode` | `mode`* | Y | 状态修改/交互执行 | Set PICO Assistant's environment perception mode while keeping the assistant and current VS2T conversation active. On first use, this dis... |
| `system_control.adjust_brightness` | `target_value`*, `delta`* | Y | 状态修改/交互执行 | - |
| `system_control.adjust_controller_vibration` | `delta`* | Y | 状态修改/交互执行 | - |
| `system_control.adjust_ipd` | - | Y | 状态修改/交互执行 | - |
| `system_control.adjust_optical_lens_parameters` | - | Y | 状态修改/交互执行 | - |
| `system_control.adjust_proximity_sensitivity` | `delta`*, `target_value`* | Y | 状态修改/交互执行 | - |
| `system_control.adjust_virtual_scene` | `delta`*, `target_value`* | Y | 状态修改/交互执行 | - |
| `system_control.adjust_volume` | `package_name`*, `delta`*, `target_value`*, `targetLanguage`* | Y | 状态修改/交互执行 | 调节系统或指定应用的音量。 优先根据 package_name 尝试使用 SpaceAudioManager 调节指定应用的音量： - 若未传入包名，或应用不支持/未暴露可控的媒体会话，则退化为调节系统音量。 - 若应用未安装，则直接返回“应用未安装”的错误提示。 |
| `system_control.close` | `package_name`*, `window_id`*, `targetLanguage`* | Y | 状态修改/交互执行 | - |
| `system_control.close_all_application` | - | Y | 高危/不可逆或中断级 | - |
| `system_control.close_launchPad` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_no_disturb_mode` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_notification` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_pico_assistant` | - | Y | 状态修改/交互执行 | 关闭当前可见的 PICO 助手悬浮球，并释放当前会话资源。 |
| `system_control.close_quicksetting` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_setting_bluetooth` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_setting_wifi` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_task_center` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_travel_mode` | - | Y | 状态修改/交互执行 | - |
| `system_control.close_virtual_scene` | - | Y | 状态修改/交互执行 | - |
| `system_control.copy_text_to_clipboard` | `text`* | Y | 状态修改/交互执行 | Copy the specified text to the system clipboard. This copies the supplied text parameter, not the current selection in another application. |
| `system_control.delete_spatial_cloud_data` | - | Y | 高危/不可逆或中断级 | - |
| `system_control.maximize_display` | `window_id`* | Y | 状态修改/交互执行 | - |
| `system_control.minimize_display` | `window_id`* | Y | 状态修改/交互执行 | 最小化（隐藏、收起）指定窗口，保留窗口容器和当前尺寸。 |
| `system_control.open` | `package_name`*, `targetLanguage`* | Y | 状态修改/交互执行 | - |
| `system_control.open_about_device` | - | Y | 只读/查询或视图打开 | - |
| `system_control.open_account_center` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_app_permission_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_application_management_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_assistant_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_controller_config` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_display_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_eye_hand_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_feedback` | `targetLanguage`* | Y | UI 导航/焦点切换 | - |
| `system_control.open_general_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_input_lanuage_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_input_method_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_launchPad` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_no_disturb_mode` | `mode`* | Y | UI 导航/焦点切换 | - |
| `system_control.open_notification` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_notification_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_perception_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_quicksetting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_safety_boundary_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_screencast_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_setting_bluetooth` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_setting_wifi` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_sound_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_system_update` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_task_center` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_travel_mode` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_virtual_scene` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_virtual_setting` | - | Y | UI 导航/焦点切换 | - |
| `system_control.open_website` | `url`* | Y | UI 导航/焦点切换 | - |
| `system_control.paste_text_from_clipboard` | - | Y | 状态修改/交互执行 | Paste the current clipboard content into the focused editable field. This sends one paste action to the focused window. It does not press... |
| `system_control.pause_music` | `package_name`*, `hovered_package_name`*, `targetLanguage`* | Y | 状态修改/交互执行 | - |
| `system_control.play_music` | `package_name`*, `hovered_package_name`*, `targetLanguage`* | Y | 状态修改/交互执行 | Play a controllable media source, or open Qishui Music when no source is available. |
| `system_control.power_off` | - | Y | 高危/不可逆或中断级 | - |
| `system_control.query_clipboard_text` | - | Y | 只读/查询或视图打开 | Query the latest plain-text item in the system clipboard. This function is intended only for explicit user requests asking what is curren... |
| `system_control.query_system_battery_status` | `items`* | Y | 只读/查询或视图打开 | - |
| `system_control.query_system_toggle_status` | `items`* | Y | 只读/查询或视图打开 | Query one or more device system status values. Use `SYSTEM_TIME` to return the device wall-clock time formatted in the device's local tim... |
| `system_control.reboot` | - | Y | 高危/不可逆或中断级 | - |
| `system_control.recalibrate_eye_tracking` | - | Y | 状态修改/交互执行 | - |
| `system_control.recalibrate_hand_tracking` | - | Y | 状态修改/交互执行 | - |
| `system_control.recalibrate_room` | - | Y | 状态修改/交互执行 | - |
| `system_control.reposition_view` | - | Y | 状态修改/交互执行 | - |
| `system_control.screenshot` | - | Y | 状态修改/交互执行 | - |
| `system_control.set_camera_setting` | - | Y | 状态修改/交互执行 | - |
| `system_control.set_screen_timeout` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.start_screen_recording` | - | Y | 状态修改/交互执行 | - |
| `system_control.stop_screen_recording` | - | Y | 状态修改/交互执行 | - |
| `system_control.toggle_auto_update` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_auto_wake` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_bluetooth` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_boundary_wall_height` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_controller_passthrough` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_controller_vibration` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_controller_vibration_alert` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_eye_protection_mode` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_human_passthrough` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_keyboard_passthrough` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_left_right_hand` | `hand`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_log_recording` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_lying_mode` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_position_tracking` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_power_saving_mode` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_quick_passthrough_mode` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_recording_after_screen_off` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_screen_on_recording` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_spatial_cloud` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_system_vibration` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_velocity_sensor` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_video_enhancement` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.toggle_wifi` | `status`* | Y | 状态修改/交互执行 | - |
| `system_control.uninstall_app` | `package_name`*, `targetLanguage`* | Y | 高危/不可逆或中断级 | - |
| `system_control.web_search` | `keywords`* | Y | 状态修改/交互执行 | 将用户输入作为搜索关键词，在 PICO 浏览器中发起网页搜索并展示搜索结果页。 与 open_website 不同，这里只把关键词交给浏览器，由浏览器按当前默认搜索引擎生成搜索页； 底层通过标准搜索 Intent（ACTION_SEARCH + SearchManager.... |
| `system_control.zoom_in` | `window_id`*, `ratio`* | Y | 状态修改/交互执行 | - |
| `system_control.zoom_out` | `window_id`*, `ratio`* | Y | 状态修改/交互执行 | - |
| `vui.execute` | `task_id`*, `action`*, `element_id`*, `page_version`*, `text`*, `progress`, `window_id`, `extra` | Y | 状态修改/交互执行 | 执行 Framework 原生无障碍动作。 |
| `vui.finish` | `task_id`*, `result` | Y | 状态修改/交互执行 | 结束当前 VUI 多步操作。 |
| `vui.observe` | `task_id`*, `window_id`*, `extra` | Y | 只读/查询或视图打开 | 读取冻结窗口的最新 ViewTree。 |
| `vui.request_authorization` | `window_id`* | Y | 状态修改/交互执行 | - |

### `com.picoxr.browser`（77 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_browser.add_bookmark_folder` | `name`* | Y | 状态修改/交互执行 | Creates a named folder in the open bookmark manager's current directory, or in the bookmark bar. Refreshes the bookmark list through the ... |
| `pico_browser.bookmarkCurrentPage` | - | Y | 状态修改/交互执行 | 将当前活动页面直接添加到书签根目录。 |
| `pico_browser.cancel_download_by_keywords` | `keywords`, `matchType` | Y | 状态修改/交互执行 | 按文件名匹配并取消下载中或等待中的任务，同时删除部分文件；不包含已暂停任务，最近一条按开始下载时间选择。 |
| `pico_browser.clear_browsing_data` | `dataTypes`* | Y | 高危/不可逆或中断级 | 清理浏览器浏览数据，包括缓存、Cookie、密码、表单、下载记录等。对应浏览器隐私设置中的清除浏览数据功能。 |
| `pico_browser.closeCurrentTab` | - | Y | 状态修改/交互执行 | 关闭当前聚焦窗口中的活动标签页。 |
| `pico_browser.closeWindow` | - | Y | 高危/不可逆或中断级 | 关闭当前聚焦的浏览器窗口。 |
| `pico_browser.close_all_tab` | - | Y | 状态修改/交互执行 | 关闭当前聚焦窗口中的全部标签页，实际效果等同于关闭当前浏览器窗口。 |
| `pico_browser.close_find_in_page` | - | Y | 状态修改/交互执行 | 取消当前页内查找并关闭查找栏；查找栏已关闭时仍按成功处理。 |
| `pico_browser.close_other_tabs_except_current` | - | Y | 状态修改/交互执行 | 关闭当前窗口中除活动标签页和 pinned 标签页以外的所有标签页。 |
| `pico_browser.close_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词关闭标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.close_tabs_to_left_of_current` | - | Y | 状态修改/交互执行 | 关闭当前窗口中活动标签页左侧的所有未 pinned 标签页。 |
| `pico_browser.close_tabs_to_right_of_current` | - | Y | 状态修改/交互执行 | 关闭当前窗口中活动标签页右侧的所有未 pinned 标签页。 |
| `pico_browser.copy_url_to_clipboard` | - | Y | 状态修改/交互执行 | 将当前活动标签页的当前 URL 复制到系统剪贴板。 |
| `pico_browser.delete_bookmarks_by_keywords` | `keywords`*, `matchType` | Y | 高危/不可逆或中断级 | 删除当前书签管理页目录中匹配标题的书签；管理页未打开时失败。 不删除文件夹，不递归搜索子文件夹。 |
| `pico_browser.delete_history_by_keywords` | `keywords`*, `matchType` | Y | 高危/不可逆或中断级 | 仅普通浏览历史决定匹配、澄清、返回码和 count，无匹配返回 1004；最近关闭仅在成功删除普通历史后附带清理，其失败不影响结果。 按标题关键词删除浏览历史和最近关闭记录。 |
| `pico_browser.delete_history_by_time_range` | `durationUnit`*, `durationValue`* | Y | 高危/不可逆或中断级 | 删除从端侧当前时间向前推算指定时长范围内的所有浏览历史记录，并按相同时间范围删除最近关闭的标签页记录，无需二次确认。 |
| `pico_browser.duplicate_current_tab` | - | Y | 状态修改/交互执行 | 在当前标签页右侧复制活动标签页的 URL，并保留 pinned 状态。 |
| `pico_browser.duplicate_tab_by_keywords` | `keywords`* | Y | 状态修改/交互执行 | 按标题关键词复制当前窗口的单个标签页，多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清。 |
| `pico_browser.enter_fullscreen` | - | Y | 状态修改/交互执行 | 触发当前网页中的 Pico 视频播放器进入全屏。 |
| `pico_browser.exit_fullscreen` | - | Y | 状态修改/交互执行 | 触发当前网页中的 Pico 视频播放器退出全屏。 |
| `pico_browser.find_in_page_next` | - | Y | 状态修改/交互执行 | 使用已打开页内查找栏中的关键词跳转到下一个匹配项。 |
| `pico_browser.find_in_page_previous` | - | Y | 状态修改/交互执行 | 使用已打开页内查找栏中的关键词跳转到上一个匹配项。 |
| `pico_browser.focus_address_bar` | - | Y | UI 导航/焦点切换 | 将光标焦点定位到浏览器地址栏（地址栏/omnibox），可直接输入URL或搜索内容。支持预填充文本。 |
| `pico_browser.goHome` | - | Y | 状态修改/交互执行 | 在当前聚焦窗口的活动标签页中打开主页。 |
| `pico_browser.hideBookmarkBar` | - | Y | 状态修改/交互执行 | 隐藏当前窗口的书签栏。 |
| `pico_browser.media_volume_down` | `volume`* | Y | 状态修改/交互执行 | 调小当前网页媒体的音量。 |
| `pico_browser.media_volume_up` | `volume`* | Y | 状态修改/交互执行 | 调大当前网页媒体的音量。 |
| `pico_browser.move_bookmarks_to_folder` | `keywords`*, `folderName`*, `matchType` | Y | 状态修改/交互执行 | 将当前书签管理页目录中匹配标题的书签移动到指定文件夹；管理页未打开时失败。 源书签不递归搜索，目标文件夹在整个书签树中查找，不含首页快捷入口集合。 |
| `pico_browser.move_current_tab_to_new_window` | - | Y | 状态修改/交互执行 | 将当前活动标签页的 URL 和 pinned 状态重建到保持原窗口隐私模式的新窗口，并关闭源标签页。 |
| `pico_browser.move_tab_to_new_window_by_keywords` | `keywords`* | Y | 状态修改/交互执行 | 按标题关键词将当前窗口的单个标签页移至保持原窗口隐私模式的新窗口，多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清。 |
| `pico_browser.mute_current_tab` | - | Y | 状态修改/交互执行 | 将当前活动标签页设为静音。 |
| `pico_browser.mute_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词静音标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.newIncognitoWindow` | - | Y | 状态修改/交互执行 | 以当前聚焦窗口为上下文，打开一个隐身新窗口。 |
| `pico_browser.newTab` | - | Y | 状态修改/交互执行 | 在当前聚焦的浏览器窗口中打开一个新标签页。 |
| `pico_browser.newWindow` | - | Y | 状态修改/交互执行 | 以当前聚焦窗口为上下文，打开一个普通新窗口。 |
| `pico_browser.next_page` | - | Y | 状态修改/交互执行 | 在当前活动标签页中前进到下一条浏览历史。 |
| `pico_browser.open_downloaded_file_by_keywords` | `keywords` | Y | UI 导航/焦点切换 | 按文件名匹配已完成记录并用系统默认应用打开，每次最多打开一个文件，最近一条按下载完成时间选择。 |
| `pico_browser.pause` | - | Y | 状态修改/交互执行 | 暂停当前网页中的 Pico 视频播放器。 |
| `pico_browser.pause_download_by_keywords` | `keywords`, `matchType` | Y | 状态修改/交互执行 | 按文件名匹配并暂停下载中或等待中的任务，最近一条按开始下载时间选择。 |
| `pico_browser.pin_current_tab` | - | Y | 状态修改/交互执行 | 将当前活动标签页设为 pinned。 |
| `pico_browser.pin_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词固定标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.play` | - | Y | 状态修改/交互执行 | 播放当前网页中的 Pico 视频播放器。 |
| `pico_browser.previous_page` | - | Y | 状态修改/交互执行 | 在当前活动标签页中后退到上一条浏览历史。 |
| `pico_browser.reloadCurrentTab` | - | Y | 状态修改/交互执行 | 刷新当前聚焦窗口中的活动标签页。 |
| `pico_browser.reload_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词刷新标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.rename_bookmark` | `keywords`*, `newName`* | Y | 状态修改/交互执行 | 重命名当前书签管理页目录中的单个书签或文件夹；管理页未打开时失败。 多个完整标题匹配或无完整匹配时的多个部分匹配返回 900100 澄清，不递归搜索子文件夹。 |
| `pico_browser.reopenClosedTab` | - | Y | 状态修改/交互执行 | 在当前聚焦窗口中重新打开最近关闭的标签页。 |
| `pico_browser.resume_download_by_keywords` | `keywords`, `matchType` | Y | 状态修改/交互执行 | 按文件名匹配并继续已暂停任务，最近一条按暂停时间选择。 |
| `pico_browser.retry_download_by_keywords` | `keywords`, `matchType` | N | 状态修改/交互执行 | 按文件名匹配并重试失败任务，最近一条按失败时间选择。 |
| `pico_browser.scroll_to_bottom` | - | Y | UI 导航/焦点切换 | 将当前活动网页滚动到页面底部。 |
| `pico_browser.scroll_to_top` | - | Y | UI 导航/焦点切换 | 将当前活动网页滚动到页面顶部。 |
| `pico_browser.search_bookmarks_open` | `keywords`*, `matchType` | Y | 状态修改/交互执行 | 按标题搜索本地书签，在当前窗口的新标签页中打开匹配结果。 |
| `pico_browser.seek` | `seconds`* | Y | 状态修改/交互执行 | 将当前网页中的 Pico 视频播放器跳转到指定秒位置。 |
| `pico_browser.seek_relative` | `direction`*, `seconds`* | Y | 状态修改/交互执行 | 相对当前进度快进或快退当前网页视频。 返回参数 position 为跳转后的 HH:mm:ss 时间字符串，始终包含时、分、秒。 |
| `pico_browser.set_playback_rate` | `rate`* | Y | 状态修改/交互执行 | 设置当前网页视频的播放倍速。 |
| `pico_browser.showBookmarkBar` | - | Y | 只读/查询或视图打开 | 显示当前窗口的书签栏。 |
| `pico_browser.showBookmarkManager` | - | Y | 只读/查询或视图打开 | 在当前聚焦窗口中打开书签管理面板。 |
| `pico_browser.showDownloads` | - | Y | 只读/查询或视图打开 | 在当前聚焦窗口中打开下载内容面板。 |
| `pico_browser.showFindInPage` | `keyword` | Y | 只读/查询或视图打开 | 在当前活动页面中打开页内查找栏，传入关键词时启动查找。 |
| `pico_browser.showHistory` | - | Y | 只读/查询或视图打开 | 在当前聚焦窗口中打开历史记录面板。 |
| `pico_browser.showMainMenu` | - | Y | 只读/查询或视图打开 | 打开当前窗口的主菜单。 |
| `pico_browser.showSettings` | - | Y | 只读/查询或视图打开 | 在当前聚焦窗口中打开设置面板。 |
| `pico_browser.stopCurrentTab` | - | Y | 状态修改/交互执行 | 停止当前聚焦窗口中活动标签页的加载。 |
| `pico_browser.switch_mode` | `mode`* | Y | UI 导航/焦点切换 | 显式切换当前活动网页的 UA 模式。 |
| `pico_browser.switch_tab` | `index`* | Y | UI 导航/焦点切换 | 按用户可见的 1-based 序号切换当前窗口中的标签页。 |
| `pico_browser.switch_tab_by_keywords` | `keywords`* | Y | UI 导航/焦点切换 | 根据标题关键字切换当前窗口的标签页，多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清。 |
| `pico_browser.switch_to_last_used_tab` | - | Y | UI 导航/焦点切换 | 在当前标签页与上一个查看过的标签页之间快速来回切换。 |
| `pico_browser.switch_to_next_tab` | - | Y | UI 导航/焦点切换 | 切换到当前标签页右侧相邻的标签页，最右侧时循环回到第一个标签页。 |
| `pico_browser.switch_to_previous_tab` | - | Y | UI 导航/焦点切换 | 切换到当前标签页左侧相邻的标签页，最左侧时循环到最后一个标签页。 |
| `pico_browser.unmute_current_tab` | - | Y | 状态修改/交互执行 | 取消当前活动标签页的静音状态。 |
| `pico_browser.unmute_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词取消静音标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.unpin_current_tab` | - | Y | 状态修改/交互执行 | 取消当前活动标签页的 pinned 状态。 |
| `pico_browser.unpin_tabs_by_keywords` | `keywords`*, `matchType`, `windowScope` | Y | 状态修改/交互执行 | 按标题关键词取消固定标签页；single 多个完整匹配或无完整匹配时的多个部分匹配返回 900100 澄清，all 操作全部匹配项。 |
| `pico_browser.zoom_in` | - | Y | 状态修改/交互执行 | 将当前活动网页缩放到下一个更大的固定档位。 |
| `pico_browser.zoom_out` | - | Y | 状态修改/交互执行 | 将当前活动网页缩放到下一个更小的固定档位。 |
| `pico_browser.zoom_reset` | - | Y | 状态修改/交互执行 | 将当前活动网页缩放重置为默认档位；已是默认档位时仍按成功处理。 |
| `pico_browser.zoom_to` | `percent`* | Y | 状态修改/交互执行 | Sets the current page zoom directly to the specified percentage. |

### `com.picovr.store`（31 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_store.app_auto_update_switch` | `state`*, `extra` | Y | UI 导航/焦点切换 | Enables or disables automatic updates for installed apps. |
| `pico_store.app_library_open` | `extra`* | Y | 状态修改/交互执行 | 打开应用库页面。 |
| `pico_store.app_management` | `extra`* | Y | 状态修改/交互执行 | 打开应用管理页。 |
| `pico_store.app_management_updates_tab` | `extra` | Y | 状态修改/交互执行 | Opens the installed-app list in App Management. |
| `pico_store.buy` | `app_id`, `app_name`, `extra` | Y | 高危/不可逆或中断级 | Opens the detail page without clicking a paid purchase button. Free acquisition and other purchase-deck states retain their existing beha... |
| `pico_store.download` | `app_id`, `app_name`, `extra`, `action` | Y | 状态修改/交互执行 | Delivers an app using its current purchase-deck state. app_id takes precedence over app_name. When app_id is absent, an exact app_name ca... |
| `pico_store.game_library_open` | `extra`* | Y | 状态修改/交互执行 | 打开游戏库页面。 |
| `pico_store.get` | `app_id`, `app_name`, `extra`, `action` | Y | 状态修改/交互执行 | Uses the download delivery state machine and opens the target detail for reply states. Prompt codes are the same as [download]. |
| `pico_store.install` | `app_id`, `app_name`, `extra` | Y | 状态修改/交互执行 | - |
| `pico_store.navigate_to_recommendation_tab` | `navigation_id`*, `extra` | Y | UI 导航/焦点切换 | 打开推荐页。 |
| `pico_store.open_downloads` | `extra`* | Y | UI 导航/焦点切换 | 打开下载管理页。 |
| `pico_store.open_search` | `query`, `extra` | Y | UI 导航/焦点切换 | 在 PICO 应用商店中执行搜索。 |
| `pico_store.open_search_page` | `query`, `extra` | Y | UI 导航/焦点切换 | 打开 PICO 应用商店的搜索首页，不执行具体搜索。 |
| `pico_store.store_auto_update_switch` | `state`*, `extra` | Y | UI 导航/焦点切换 | Enables or disables automatic store self-updates. |
| `pico_store.store_version_upgrade` | `extra` | Y | 状态修改/交互执行 | - |
| `pico_store.update_all_apps` | `extra` | Y | 状态修改/交互执行 | - |
| `pico_store.view_comments` | `app_id`, `app_name`, `extra` | Y | 只读/查询或视图打开 | Opens the comment section of an app's store detail page. |
| `pico_store.view_details` | `app_id`, `app_name`, `extra` | Y | 只读/查询或视图打开 | Opens the store detail page for an app. |
| `pico_store.view_leaderboard` | `leaderboard_code`*, `extra`* | Y | 只读/查询或视图打开 | 打开排行榜页面。 |
| `pico_store.view_my_center` | `extra`* | Y | 只读/查询或视图打开 | 打开「我的」个人中心页。 |
| `pico_store.view_my_coupons` | `extra`* | Y | 只读/查询或视图打开 | 打开我的优惠券页。 |
| `pico_store.view_my_order_history` | `extra`* | Y | 只读/查询或视图打开 | 打开购买记录页。 |
| `pico_store.view_my_p_coin_account` | `extra`* | Y | 只读/查询或视图打开 | Opens the P-coin account page. |
| `pico_store.view_my_payments` | `extra`* | Y | 只读/查询或视图打开 | 打开支付方式管理页。 |
| `pico_store.view_my_setting` | `extra`* | Y | 只读/查询或视图打开 | 打开设置页。 |
| `pico_store.view_my_subscriptions` | `extra`* | Y | 只读/查询或视图打开 | 打开我的订阅页。 |
| `pico_store.view_my_test_app` | `extra`* | Y | 只读/查询或视图打开 | 打开测试应用页。 |
| `pico_store.view_my_wishlist` | `extra`* | Y | 只读/查询或视图打开 | 打开心愿单页。 |
| `pico_store.view_redemption_center` | `extra`* | Y | 只读/查询或视图打开 | 打开兑换中心页。 |
| `pico_store.view_store_home` | `extra`* | Y | 只读/查询或视图打开 | 打开商店首页。 |
| `pico_store.wishlist` | `app_id`, `app_name`, `action`, `extra` | Y | 状态修改/交互执行 | Updates the wishlist and opens the app's store detail page. |

### `com.ss.android.picotv`（18 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_tv.adjust_screen_size` | `sizeAction`*, `sizePreset`*, `scale`*, `extra`* | Y | 状态修改/交互执行 | 调整当前点播观影屏幕大小。 |
| `pico_tv.adjust_volume` | `volumeAction`*, `value`*, `extra`* | Y | 状态修改/交互执行 | 调整当前播放器音量。 |
| `pico_tv.close_mono2stereo` | `extra`* | Y | 状态修改/交互执行 | 关闭当前视频内容的 2D 转 3D 效果。 适用于用户希望关闭 3D，恢复普通 2D 观看模式的场景。 版权点播视频支持该能力；国内包中的 Aweme 视频与 Aweme 直播也支持，海外与 `ttp` 包仅在点播场景下生效。 |
| `pico_tv.exit_playback` | `extra`* | Y | 状态修改/交互执行 | 退出当前播放页并返回上一层业务页面。 适用于用户正在播放页，希望退出当前播放上下文并回到上一层页面或业务容器的场景。 该能力本质上是退出播放页，而不是关闭应用。 |
| `pico_tv.next_video` | `extra`* | Y | 状态修改/交互执行 | 切到当前内容的下一个视频、下一集或下一直播间。 适用于用户希望切到“下一集”“下一个视频”“下一个直播间”的场景。 点播场景通常切到下一集；国内Aweme视频或直播场景则切到下一条短视频或下一个直播间。 // Aime生成 |
| `pico_tv.open_feature` | `tabname`*, `extra`* | Y | UI 导航/焦点切换 | 打开 PicoTV 的目标主入口或发现页频道。 `home` 打开第一个主 tab，适用于首页、精选页、造梦页意图； `feed` 打开第二个主 tab，即发现页。频道名称用于切换发现页顶部频道。 `dream`、`seedance`、`pis` 兼容为 `home`，`d... |
| `pico_tv.open_mono2stereo` | `extra`* | Y | UI 导航/焦点切换 | 开启当前视频内容的 2D 转 3D 效果。 适用于用户正在观看支持 2D 转 3D 的视频内容，并希望开启立体效果的场景。 版权点播视频支持该能力；国内包中的 Aweme 视频与 Aweme 直播也支持，海外与 `ttp` 包仅在点播场景下生效。 |
| `pico_tv.pause_video` | `extra`* | Y | 状态修改/交互执行 | 暂停当前正在播放的视频内容。 适用于用户正在观看内容并希望暂停当前播放的场景。 该能力依赖当前播放上下文，不接受额外业务参数。 |
| `pico_tv.previous_video` | `extra`* | Y | 状态修改/交互执行 | 切到当前内容的上一个视频或上一个直播间。 适用于用户希望回到“上一条短视频”“上一个直播间”等上一个播放对象的场景。 当前实现主要覆盖国内包中的Aweme视频和直播场景，版权点播默认不支持上一条恢复。 // Aime生成 |
| `pico_tv.resume_video` | `extra`* | Y | 状态修改/交互执行 | 恢复当前已暂停的视频内容。 适用于用户已经在播放页，并且内容处于暂停态的场景。 该能力依赖当前播放上下文，不需要额外指定内容。 |
| `pico_tv.search_video` | `query`*, `user_input`*, `extra`* | Y | 状态修改/交互执行 | 根据搜索词发起 PicoTV 站内搜索。 适用于用户明确表达“搜索某个影视内容、频道、主题词”的场景。 `query` 是首选结构化关键词；如果为空，则回退使用 `user_input` 作为搜索词。 |
| `pico_tv.seek_playback` | `seekMode`*, `seconds`*, `extra`* | Y | 状态修改/交互执行 | 快进、快退或跳转到指定播放时间。 |
| `pico_tv.select_feed_source` | `videoName`, `option`, `extra` | Y | 状态修改/交互执行 | 按名称选择片源，当前 MainFeed 未命中时进入播前搜索并尝试自动起播。 `random` 仍只在当前 MainFeed 可见卡片中选择。 `random` 仅在当前 MainFeed 的标准 VOD 可见卡中选择，成功不保证起播。 未同意隐私声明时返回 code=20... |
| `pico_tv.set_playback_speed` | `speedAction`*, `speed`*, `extra`* | Y | 状态修改/交互执行 | 设置当前播放器倍速。 |
| `pico_tv.set_public_screen_visibility` | `visible`*, `extra`* | Y | 状态修改/交互执行 | - |
| `pico_tv.switch_aweme_feed_tab` | `targetTab`*, `extra`* | Y | UI 导航/焦点切换 | - |
| `pico_tv.switch_resolution` | `resolutionIntent`*, `resolutionLabel`*, `extra`* | Y | UI 导航/焦点切换 | - |
| `pico_tv.switch_viewing_scene` | `targetScene`*, `extra`* | Y | UI 导航/焦点切换 | 切换当前观影场景。 适用于进入极黑模式、户外星空、臻影空间，或退出观影场景回到普通窗口的场景。 `targetScene` 不传时默认进入极黑 / 黑场场景；退出必须显式传入 `exit_scene`。 |

### `com.picoxr.files`（17 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `file_manager.deleteItem` | `itemName`* | Y | 高危/不可逆或中断级 | - |
| `file_manager.duplicateItem` | `itemName`* | Y | 状态修改/交互执行 | - |
| `file_manager.emptyTrash` | - | Y | 高危/不可逆或中断级 | - |
| `file_manager.getItemInfo` | `itemName`* | Y | 只读/查询或视图打开 | - |
| `file_manager.goHome` | - | Y | 状态修改/交互执行 | - |
| `file_manager.goToParentDirectory` | - | Y | 状态修改/交互执行 | - |
| `file_manager.newFolder` | `name`* | Y | 状态修改/交互执行 | - |
| `file_manager.newWindow` | - | Y | 状态修改/交互执行 | - |
| `file_manager.openItem` | `itemName`* | Y | 状态修改/交互执行 | - |
| `file_manager.openTrash` | - | Y | 状态修改/交互执行 | - |
| `file_manager.renameItem` | `itemName`*, `newName`* | Y | 状态修改/交互执行 | - |
| `file_manager.restoreFromTrash` | `itemName`* | Y | 状态修改/交互执行 | - |
| `file_manager.selectAll` | - | Y | 状态修改/交互执行 | - |
| `file_manager.setSortBy` | `field`* | Y | 状态修改/交互执行 | - |
| `file_manager.setSortOrder` | `order`* | Y | 状态修改/交互执行 | - |
| `file_manager.showRecent` | - | Y | 只读/查询或视图打开 | - |
| `file_manager.switchFileViewMode` | `mode`* | Y | UI 导航/焦点切换 | - |

### `com.picoxr.videoplayer`（11 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_player.adjust_screen_height` | `operation`*, `angle`, `extra` | Y | 状态修改/交互执行 | 调节画面高低（PMAX 中心高度 / 极黑仰角，端侧按当前场景分派）。 |
| `pico_player.fast_backward` | `seconds`, `extra` | Y | 状态修改/交互执行 | 快退当前播放的视频内容。 |
| `pico_player.fast_forward` | `seconds`, `extra` | Y | 状态修改/交互执行 | 快进当前播放的视频内容。 |
| `pico_player.next` | `extra` | Y | 状态修改/交互执行 | 切换到下一个视频。 |
| `pico_player.pause` | `extra` | Y | 状态修改/交互执行 | 暂停当前正在播放的视频内容。 适用于用户正在观看内容并希望暂停当前播放的场景。 该能力依赖当前播放上下文，不接受额外业务参数。 |
| `pico_player.play` | `extra` | Y | 状态修改/交互执行 | 恢复当前已暂停的视频内容。 适用于用户已经在播放页，并且内容处于暂停态的场景。 该能力依赖当前播放上下文，不需要额外指定内容。 |
| `pico_player.previous` | `extra` | Y | 状态修改/交互执行 | 切换到上一个视频。 |
| `pico_player.resize_screen` | `operation`*, `scale`, `extra` | Y | 状态修改/交互执行 | 在当前观影场景内调节虚拟屏幕尺寸。 |
| `pico_player.seek` | `seconds`, `fraction`, `extra` | Y | 状态修改/交互执行 | 跳转到指定位置。 |
| `pico_player.set_playback_speed` | `speed`*, `extra` | Y | 状态修改/交互执行 | 设置播放速度。 |
| `pico_player.switch_viewing_scene` | `scene`*, `extra` | Y | UI 导航/焦点切换 | 切换到指定的观影场景。 |

### `com.bytedance.os.feedback`（7 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_feedback.clearContact` | - | Y | 状态修改/交互执行 | 清空当前反馈表单的联系方式。 |
| `pico_feedback.clearDescription` | - | Y | 状态修改/交互执行 | 清空当前反馈表单的问题描述。 |
| `pico_feedback.fillInFeedback` | `module`*, `description`*, `category`, `frequency`, `contact`, `shareLog`, `attachScreenshot`, `attachScreenRecording` | Y | 状态修改/交互执行 | 打开问题反馈并用新的非媒体字段替换当前草稿。 |
| `pico_feedback.selectModule` | `module`* | Y | 状态修改/交互执行 | 选择当前反馈表单的模块。 |
| `pico_feedback.setContact` | `contact`* | Y | 状态修改/交互执行 | 设置当前反馈表单的联系方式。 |
| `pico_feedback.setDescription` | `text`*, `append` | Y | 状态修改/交互执行 | 设置或追加当前反馈表单的问题描述。 |
| `pico_feedback.submit` | - | Y | 高危/不可逆或中断级 | 提交当前已经填写的反馈表单。 |

### `com.picovr.picostreamassistant`（7 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `pico_connect.add_screen` | `extra` | Y | 状态修改/交互执行 | Add a new screen or window during the current desktop stream and auto-layout it. If the limit is reached, do not add and return a prompt. |
| `pico_connect.desktop_streaming` | `extra` | Y | 状态修改/交互执行 | Exit the current game streaming session while keeping the PC connection, and return to desktop streaming or the headset home screen. |
| `pico_connect.game_streaming` | `extra` | Y | 状态修改/交互执行 | Enter game streaming. |
| `pico_connect.minimize_screen` | `screen_id`, `extra` | Y | 状态修改/交互执行 | Minimize the target screen or window, or collapse it to the taskbar / thumbnail area. If screen_id is not provided, it applies to the cur... |
| `pico_connect.start_streaming` | `extra` | Y | 状态修改/交互执行 | Select a discovered computer, connect to it, and let the existing repository state machine continue with display detection and desktop st... |
| `pico_connect.stop_streaming` | `extra` | Y | 高危/不可逆或中断级 | Stop the current streaming session, disconnect from the PC, and then return to the main screen. |
| `pico_connect.toggle_mouse_keyboard_control` | `enable`*, `extra` | Y | 状态修改/交互执行 | Enable or disable the reverse control of keyboard/mouse from the headset to the PC during the current desktop stream. Typical query examp... |

### `com.picoxr.worldspace`（7 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `system_control.maximize_display` | `window_id`* | Y | 状态修改/交互执行 | - |
| `system_control.zoom_in` | `window_id`*, `ratio`* | Y | 状态修改/交互执行 | - |
| `system_control.zoom_out` | `window_id`*, `ratio`* | Y | 状态修改/交互执行 | - |
| `worldspace.resize_window` | `window_id`*, `direction`*, `level`* | Y | 状态修改/交互执行 | - |
| `worldspace.set_window_distance` | `window_id`*, `direction`*, `level` | Y | 状态修改/交互执行 | - |
| `worldspace.set_window_position_in_fov` | `window_id`*, `position`* | Y | 状态修改/交互执行 | - |
| `worldspace.switch_system_scene` | `scene`* | Y | UI 导航/焦点切换 | - |

### `com.ss.android.dreams`（7 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `immersive_studio.copyPrompt` | `extra` | Y | 状态修改/交互执行 | 将当前“我的”页面已经打开且可操作的 Prompt 弹窗文本复制到系统剪贴板。 本能力不会自动打开页面或弹窗，也不会返回 Prompt 原文。 |
| `immersive_studio.createSameStyle` | `extra` | Y | 状态修改/交互执行 | 在当前播控可显示拍同款或续写按钮且没有其他非播控界面时，执行该按钮对应的动作， 基于当前梦境请求打开并预填创作输入框。本能力不会自动提交生成。 |
| `immersive_studio.playDream` | `action`*, `seek_seconds`*, `volume_percent`*, `extra` | Y | 状态修改/交互执行 | 控制当前活动播放中的梦境，或唤出播控并展开设置菜单。所有动作都要求已有当前 Player 会话；不会按标题或内容 ID 创建新播放。调用会尝试恢复已有 Player 前台， 当前存在弹窗、剧情树、H5 或其他非播控覆盖界面时不执行。 query_info 只负责唤出播控并展... |
| `immersive_studio.recommendDreams` | `destination`*, `extra` | Y | 状态修改/交互执行 | 打开造梦空间中的一个目标功能页。支持首页、创作页、我的、造梦台、我的梦境、收藏。 一次只能打开一个目标；当用户同时要求多个目标时，应先澄清后再调用。本能力不返回推荐梦境列表。 |
| `immersive_studio.reportDream` | `extra` | Y | 状态修改/交互执行 | 为当前活动梦境请求打开举报表单。用户仍需在表单中选择原因并确认提交； 本能力不会直接提交举报。 |
| `immersive_studio.setFavorite` | `favorited`*, `extra` | Y | 状态修改/交互执行 | 设置当前活动 Player 中已发布梦境的收藏状态。favorited=true 表示收藏， favorited=false 表示取消收藏。不会按内容 ID 创建或切换播放；需要登录时应用会发起登录。 |
| `immersive_studio.setLike` | `liked`*, `extra` | Y | 状态修改/交互执行 | 设置当前活动 Player 中已发布梦境的点赞状态。liked=true 表示点赞， liked=false 表示取消点赞。不会按内容 ID 创建或切换播放；需要登录时应用会发起登录。 |

### `com.picovr.updatesystem`（3 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `system_update.check_new_system_version` | - | Y | 只读/查询或视图打开 | Check whether a new system version is available. |
| `system_update.query_current_system_version` | - | Y | 只读/查询或视图打开 | Query current system version. |
| `system_update.start_system_update` | - | Y | 高危/不可逆或中断级 | Start system update. If a verified update package has already been downloaded, this starts installation. If an update is available but no... |

### `com.obric.cae`（2 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `system_control.connect_bluetooth_device` | `type`*, `brand`*, `name`* | Y | 状态修改/交互执行 | - |
| `system_control.disconnect_bluetooth_device` | `type`*, `name`* | Y | 状态修改/交互执行 | - |

### `com.picoxr.systemui`（2 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `system_control.power_off` | - | Y | 高危/不可逆或中断级 | - |
| `system_control.reboot` | - | Y | 高危/不可逆或中断级 | - |

### `com.picoxr.qrcode`（1 项）

| Schema / 能力名 | 参数（`*` 必填） | 默认启用 | 安全分级 | 说明 |
| :--- | :--- | :---: | :--- | :--- |
| `system_control.open_qrcode` | - | Y | UI 导航/焦点切换 | Open/Go to Scan QrCode (also known as Control Center). |

