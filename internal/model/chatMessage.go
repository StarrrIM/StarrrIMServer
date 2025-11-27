package model

type MessageType uint8
type MessageStatus uint8
type EntityType uint8

const (
	User  EntityType = iota // 个人
	Group                   // 群
)

const (
	System  MessageType = iota // 系统通知/事件
	Connect                    // 登录/上线/离线等连接相关
	Chat                       // 文本聊天
	Image                      // 图片
	Audio                      // 语音
	Video                      // 视频
	File                       // 文件
)
const (
	Sending MessageType = iota // iota 从 0 开始，每行递增
	SendSuccess
	SendFailure
)

type ChatMessage struct {
	MagicNumber uint32        `json:"magic_number"`
	Version     uint8         `json:"version"`
	MsgID       uint64        `json:"msg_id"`    // 8 byte
	Timestamp   uint32        `json:"timestamp"` // unix seconds
	MsgType     MessageType   `json:"msg_type"`
	MsgStatus   MessageStatus `json:"msg_status"`
	OwnID       uint64        `json:"own_id"`
	FromID      uint64        `json:"from_id"`
	FromEntity  EntityType    `json:"from_entity"`
	ToID        uint64        `json:"to_id"`
	ToEntity    EntityType    `json:"to_entity"`
	Reserved    uint16        `json:"reserved"`
	MsgContent  string        `json:"msg_content"`
}
