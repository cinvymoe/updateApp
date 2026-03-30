// 命令相关类型定义

export interface Command {
  id: string
  device_id: string
  type: CommandType
  params?: Record<string, any>
  priority: number
  status: CommandStatus
  created_at: string
  expires_at?: string
  executed_at?: string
  result?: CommandResult
}

export type CommandType =
  | 'upgrade'
  | 'restart'
  | 'client_config_download'
  | 'client_config_upload'
  | 'app_config_download'
  | 'app_config_upload'
  | 'db_upload'
  | 'collect_logs'

export type CommandStatus = 'pending' | 'executing' | 'success' | 'failed' | 'cancelled' | 'expired'

export interface CommandResult {
  status: 'success' | 'failed'
  message: string
  executed_at: string
}

export interface CommandQueueResponse {
  device_id: string
  commands: Command[]
}
