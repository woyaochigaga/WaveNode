// 与后端 AccountTestDiagnostic 对齐，记录阶段耗时和实际模型路由。
export interface TestDiagnostic {
  request_id: string
  time: string
  elapsed_ms: number
  stage: string
  level: string
  message: string
  account_id?: number
  account_name?: string
  platform?: string
  requested_model?: string
  upstream_model?: string
}

// 导出时保留请求编号与上游账号，便于把用户看到的失败关联到服务器日志。
export function formatTestDiagnostics(entries: TestDiagnostic[]): string {
  return entries.map((entry) =>
    `${entry.time} [${entry.request_id}] [+${entry.elapsed_ms} ms] [${entry.stage}] account=${entry.account_id || '-'} ${entry.account_name || ''} model=${entry.requested_model || ''} upstream=${entry.upstream_model || ''} ${entry.message}`
  ).join('\n')
}
