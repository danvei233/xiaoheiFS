export const taskNames: Record<string,string> = {
  create: '开通实例', resize: '变更配置', delete: '销毁实例', reinstall: '重装系统',
  start: '开机', shutdown: '关机', reboot: '重启',
  create_snapshot: '创建快照', restore_snapshot: '恢复快照', delete_snapshot: '删除快照',
  create_backup: '创建备份', restore_backup: '恢复备份', delete_backup: '删除备份',
};
export const taskStates = {
  pending: ['待执行', 'default'], running: ['执行中', 'primary'], verifying: ['核对中', 'primary'],
  done: ['已完成', 'success'], failed: ['执行失败', 'danger'], unknown: ['待核实', 'warning'],
};
export const taskActive = (row: {status:string}) => ['pending', 'running', 'verifying'].includes(row.status);
export const taskKey = (row: {kind:string;id:number}) => row.kind + '-' + row.id;
