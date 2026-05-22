export interface Session {
  toId: string
  chatType: number
  lastSeq: number
  firstSeq: number
  readSeq: number
  peerReadSeq: number
}

export interface CurrentChat {
  toId: string
  chatType: number
}

export interface MessageDisplay {
  clientMsgId?: string
  text: string
  direction: 'incoming' | 'outgoing'
  seq: number | null
  read: boolean
}

export interface PendingSend {
  toId: string
  chatType: number
}
