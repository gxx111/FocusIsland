const zh = {
  periods: { day:'今日', week:'本周', month:'本月' },
  labels: { focus:'专注', break:'摸鱼', other:'其他', ignore:'忽略' },
  states: { paused:'已暂停', waiting:'等待切换应用', idle:'已离开', ignored:'已忽略', active:'记录中' },
  connecting:'连接中', storage:'存储异常', disconnected:'未连接桌面服务', unsaved:'记录尚未写入磁盘',
  drag:'拖动专注岛', expand:'展开专注岛', stats:'展开统计', pause:'暂停记录', start:'开始记录',
  close:'关闭设置', settings:'偏好设置', compact:'收起到桌面顶部', quit:'退出专注岛', hide:'隐藏到托盘',
  range:'统计周期', distribution:'时间分布', total:'活跃时长', setRate:'设置时薪', estimated:'预估',
  local:'仅本机存储', ranking:'应用排行', apps:'个应用', filter:'筛选分类', all:'全部', category:'分类',
  emptyFilter:'这个分类还没有记录', emptyRunning:'等待其他应用进入前台', empty:'还没有应用记录',
  left:'下班倒计时', finished:'今天已到下班时间', export:'导出本周期全部分类 CSV', exported:'CSV 已保存',
  rate:'时薪（元 / 小时）', leave:'下班时间', idle:'空闲暂停（分钟）', language:'界面语言',
  startup:'登录 Windows 时启动', unavailable:'启动项不可用', ignored:'忽略的应用', none:'暂无',
  restore:'恢复默认分类', privacy:'应用用时与时薪仅保存在这台电脑上。', clear:'清空使用记录',
  save:'保存设置', question:'清空全部使用记录？', cancel:'取消', confirm:'确认清空',
  warning:'计时将暂停，所有日期的记录都会被永久删除，岛屿等级和徽章也会重置。已保存的设置将保留。',
  failed:'操作失败，请重试', startupFailed:'偏好已保存，但无法更改登录启动项。'
}

const en: typeof zh = {
  periods: { day:'Today', week:'Week', month:'Month' },
  labels: { focus:'Focus', break:'Break', other:'Other', ignore:'Ignore' },
  states: { paused:'Paused', waiting:'Waiting for another app', idle:'Away', ignored:'Ignored', active:'Tracking' },
  connecting:'Connecting', storage:'Storage issue', disconnected:'Desktop service unavailable', unsaved:'Changes not saved to disk',
  drag:'Move FocusIsland', expand:'Expand FocusIsland', stats:'Show usage', pause:'Pause', start:'Start',
  close:'Close settings', settings:'Preferences', compact:'Collapse to top', quit:'Quit', hide:'Hide to tray',
  range:'Period', distribution:'Time breakdown', total:'Active time', setRate:'Set hourly rate', estimated:'Est.',
  local:'Local only', ranking:'Top apps', apps:'apps', filter:'Filter by category', all:'All', category:'category',
  emptyFilter:'No usage in this category', emptyRunning:'Waiting for another app', empty:'No usage recorded yet',
  left:'Time left', finished:'Workday over', export:'Export all categories for this period as CSV', exported:'CSV saved',
  rate:'Hourly rate (CNY)', leave:'End of workday', idle:'Idle timeout (min)', language:'Language',
  startup:'Launch at Windows sign-in', unavailable:'Startup unavailable', ignored:'Ignored apps', none:'None',
  restore:'Reset category', privacy:'Usage and hourly rate stay on this device.', clear:'Clear usage history',
  save:'Save settings', question:'Clear all history?', cancel:'Cancel', confirm:'Clear',
  warning:'Tracking will pause. All usage will be permanently deleted, resetting your island level and badges. Saved preferences will be kept.',
  failed:'Action failed. Please try again.', startupFailed:'Preferences saved. Could not update Windows startup.'
}

export const strings = { zh, en }
