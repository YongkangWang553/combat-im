export const CmdSendMsg = 1001
export const CmdPushMsg = 1002
export const CmdMsgRead = 1003
export const CmdMsgAck  = 1004
export const CmdPing    = 9001
export const CmdPong    = 9002

export const ChatTypeSingle = 1
export const ChatTypeGroup  = 2

export const ContentTypeText = 1

export interface WSMessage {
  cmd: number
  seq: number
  data: unknown
}

export interface SendMsgData {
  client_msg_id: string
  to_id: string
  chat_type: number
  content_type: number
  content: string
}

export interface PushMsgData {
  msg_id: string
  from_uid: string
  to_id: string
  chat_type: number
  content_type: number
  content: string
  seq: number
  created_at: string
}

export interface AckMsgData {
  client_msg_id: string
  msg_id: string
  seq: number
}

export interface ReadAckData {
  from_uid: string
  to_id: string
  chat_type: number
  seq: number
}

export interface ReadMsgData {
  to_id: string
  chat_type: number
  seq: number
}
