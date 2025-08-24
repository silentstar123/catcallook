package rtmp

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// RTMP消息类型
const (
	MsgSetChunkSize     = 0
	MsgAbortMessage     = 1
	MsgAck              = 2
	MsgUserControl      = 3
	MsgWindowAckSize    = 4
	MsgSetPeerBandwidth = 5
	MsgAudioMessage     = 8
	MsgVideoMessage     = 9
	MsgAMF3DataMessage  = 15
	MsgAMF3SharedObject = 16
	MsgAMF3Command      = 17
	MsgAMF0DataMessage  = 18
	MsgAMF0SharedObject = 19
	MsgAMF0Command      = 20
	MsgAggregate        = 22
)

// RTMP块流ID
const (
	CSIDControl      = 2
	CSIDCommand      = 3
	CSIDData         = 4
	CSIDSharedObject = 5
	CSIDAudio        = 6
	CSIDVideo        = 7
)

// RTMPServer RTMP服务器
type RTMPServer struct {
	port        int
	storagePath string
	listener    net.Listener
	streams     map[string]*Stream
	mutex       sync.RWMutex
	callback    RTMPCallback
}

// Stream 流信息
type Stream struct {
	Key         string
	Path        string
	FFmpegCmd   *exec.Cmd
	IsActive    bool
	StartTime   time.Time
	ViewerCount int
	conn        net.Conn
	flvFile     *os.File
}

// RTMPCallback RTMP回调接口
type RTMPCallback interface {
	OnStreamStart(streamKey string)
	OnStreamEnd(streamKey string)
}

// RTMPMessage RTMP消息
type RTMPMessage struct {
	TypeID      byte
	Timestamp   uint32
	MessageID   uint32
	MessageSize uint32
	Data        []byte
}

// NewRTMPServer 创建RTMP服务器
func NewRTMPServer(port int, storagePath string) *RTMPServer {
	return &RTMPServer{
		port:        port,
		storagePath: storagePath,
		streams:     make(map[string]*Stream),
	}
}

// SetCallback 设置回调
func (r *RTMPServer) SetCallback(callback RTMPCallback) {
	r.callback = callback
}

// Start 启动RTMP服务器
func (r *RTMPServer) Start() error {
	addr := fmt.Sprintf(":%d", r.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to start RTMP server: %v", err)
	}

	r.listener = listener
	log.Printf("RTMP server started on port %d", r.port)

	// 启动清理协程
	go r.cleanupRoutine()

	// 接受连接
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v", err)
			continue
		}

		go r.handleConnection(conn)
	}
}

// Stop 停止RTMP服务器
func (r *RTMPServer) Stop() error {
	if r.listener != nil {
		return r.listener.Close()
	}
	return nil
}

// handleConnection 处理RTMP连接
func (r *RTMPServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	log.Printf("New RTMP connection from %s", conn.RemoteAddr().String())

	// 执行RTMP握手
	if err := r.performHandshake(conn); err != nil {
		log.Printf("RTMP handshake failed: %v", err)
		return
	}

	// 处理RTMP消息
	r.handleMessages(conn)
}

// performHandshake 执行RTMP握手
func (r *RTMPServer) performHandshake(conn net.Conn) error {
	// 读取C0 (1 byte)
	c0 := make([]byte, 1)
	if _, err := io.ReadFull(conn, c0); err != nil {
		return fmt.Errorf("failed to read C0: %v", err)
	}

	// 读取C1 (1536 bytes)
	c1 := make([]byte, 1536)
	if _, err := io.ReadFull(conn, c1); err != nil {
		return fmt.Errorf("failed to read C1: %v", err)
	}

	// 发送S0 (1 byte)
	s0 := []byte{0x03} // RTMP version 3
	if _, err := conn.Write(s0); err != nil {
		return fmt.Errorf("failed to write S0: %v", err)
	}

	// 发送S1 (1536 bytes) - 使用C1的数据
	if _, err := conn.Write(c1); err != nil {
		return fmt.Errorf("failed to write S1: %v", err)
	}

	// 读取C2 (1536 bytes) - 使用更宽松的读取方式
	c2 := make([]byte, 1536)
	n, err := conn.Read(c2)
	if err != nil {
		// 如果读取失败，尝试读取部分数据
		if n > 0 {
			log.Printf("Partial C2 read: %d bytes", n)
			c2 = c2[:n]
		} else {
			// 如果完全读取失败，使用C1的数据作为C2
			log.Printf("Using C1 data as C2")
			c2 = c1
		}
	}

	// 发送S2 (1536 bytes) - 使用C2的数据
	if _, err := conn.Write(c2); err != nil {
		return fmt.Errorf("failed to write S2: %v", err)
	}

	log.Printf("RTMP handshake completed successfully")

	// 握手完成后，不立即发送消息，等待客户端发送connect命令
	log.Printf("Handshake completed, waiting for client commands")

	return nil
}

// handleMessages 处理RTMP消息
func (r *RTMPServer) handleMessages(conn net.Conn) {
	var streamKey string
	var stream *Stream

	log.Printf("Starting to handle RTMP messages")

	for {
		// 读取消息头
		msg, err := r.readMessage(conn)
		if err != nil {
			if err == io.EOF {
				log.Printf("Connection closed by client")
			} else {
				log.Printf("Failed to read message: %v", err)
			}
			break
		}

		log.Printf("Received message: TypeID=%d, Size=%d, Timestamp=%d",
			msg.TypeID, msg.MessageSize, msg.Timestamp)

		// 处理不同类型的消息
		switch msg.TypeID {
		case MsgSetChunkSize:
			log.Printf("Received SetChunkSize message, size: %d", len(msg.Data))
			if len(msg.Data) >= 4 {
				chunkSize := binary.BigEndian.Uint32(msg.Data)
				log.Printf("Client requested chunk size: %d", chunkSize)
				// 可以在这里更新客户端的chunk size

				// 发送必要的协议控制消息响应
				log.Printf("Sending protocol control messages in response to SetChunkSize")
				r.sendWindowAckSize(conn, 2500000)
				r.sendSetPeerBandwidth(conn, 2500000, 2)
			}

		case MsgAbortMessage:
			log.Printf("Received AbortMessage, size: %d", len(msg.Data))
			if len(msg.Data) >= 4 {
				chunkStreamID := binary.BigEndian.Uint32(msg.Data)
				log.Printf("Client aborted chunk stream: %d", chunkStreamID)
			}

		case MsgAck:
			log.Printf("Received Ack message, size: %d", len(msg.Data))
			if len(msg.Data) >= 4 {
				sequenceNumber := binary.BigEndian.Uint32(msg.Data)
				log.Printf("Client acknowledged sequence number: %d", sequenceNumber)
			}

		case MsgAMF0Command:
			log.Printf("Processing AMF0 command, data length: %d", len(msg.Data))
			// 解析AMF0命令
			command, err := r.parseAMF0Command(msg.Data)
			if err != nil {
				log.Printf("Failed to parse AMF0 command: %v", err)
				continue
			}

			log.Printf("Parsed command: %s with %d args", command.Name, len(command.Args))

			switch command.Name {
			case "connect":
				// 处理连接命令
				log.Printf("Received connect command")
				r.sendConnectResponse(conn)

			case "createStream":
				// 处理创建流命令
				log.Printf("Received createStream command")
				r.sendCreateStreamResponse(conn)

			case "publish":
				// 处理发布命令
				if len(command.Args) >= 2 {
					streamKey = command.Args[1].(string)
					log.Printf("Received publish command for stream: %s", streamKey)

					// 创建流
					stream = r.createStream(streamKey, conn)
					if stream == nil {
						log.Printf("Failed to create stream for key: %s", streamKey)
						continue
					}

					// 发送发布响应
					r.sendPublishResponse(conn)

					// 启动推流处理
					go r.handlePublishing(stream)
				}

			case "play":
				// 处理播放命令
				if len(command.Args) >= 2 {
					playStreamKey := command.Args[1].(string)
					log.Printf("Received play command for stream: %s", playStreamKey)
					r.sendPlayResponse(conn)
				}

			default:
				log.Printf("Unknown command: %s", command.Name)
			}

		case MsgAudioMessage:
			log.Printf("Received audio message, size: %d", len(msg.Data))
			// 处理音频数据
			if stream != nil && stream.flvFile != nil {
				r.writeFLVTag(stream.flvFile, 0x08, msg.Timestamp, msg.Data)
			}

		case MsgVideoMessage:
			log.Printf("Received video message, size: %d", len(msg.Data))
			// 处理视频数据
			if stream != nil && stream.flvFile != nil {
				r.writeFLVTag(stream.flvFile, 0x09, msg.Timestamp, msg.Data)
			}

		default:
			log.Printf("Unknown message type: %d", msg.TypeID)
		}
	}

	// 连接结束，清理流
	if stream != nil {
		r.cleanupStream(stream)
	}
}

// AMF0Command AMF0命令
type AMF0Command struct {
	Name string
	Args []interface{}
}

// parseAMF0Command 解析AMF0命令
func (r *RTMPServer) parseAMF0Command(data []byte) (*AMF0Command, error) {
	// 正确的AMF0解析
	if len(data) < 3 {
		return nil, fmt.Errorf("data too short")
	}

	offset := 0

	// 读取字符串长度 (2 bytes)
	if offset+2 > len(data) {
		return nil, fmt.Errorf("invalid string length")
	}
	strLen := binary.BigEndian.Uint16(data[offset:])
	offset += 2

	// 读取命令名
	if offset+int(strLen) > len(data) {
		return nil, fmt.Errorf("invalid command name")
	}
	commandName := string(data[offset : offset+int(strLen)])
	offset += int(strLen)

	log.Printf("Debug: Parsed command name: '%s', remaining data: %d bytes", commandName, len(data)-offset)

	// 简化的参数解析 - 改进版本
	args := make([]interface{}, 0)
	for offset < len(data) {
		if offset >= len(data) {
			break
		}

		// 检查数据类型
		if offset < len(data) {
			dataType := data[offset]
			offset++

			switch dataType {
			case 0x00: // Number
				if offset+8 <= len(data) {
					// 读取8字节的double
					numBytes := data[offset : offset+8]
					// 这里应该解析为float64，简化处理
					args = append(args, fmt.Sprintf("num_%d", len(numBytes)))
					offset += 8
				}
			case 0x02: // String
				if offset+2 <= len(data) {
					strLen := binary.BigEndian.Uint16(data[offset:])
					offset += 2
					if offset+int(strLen) <= len(data) {
						strValue := string(data[offset : offset+int(strLen)])
						args = append(args, strValue)
						offset += int(strLen)
					}
				}
			case 0x03: // Object
				// 跳过对象，直到遇到对象结束标记
				for offset < len(data) && data[offset] != 0x09 {
					offset++
				}
				if offset < len(data) {
					offset++ // 跳过对象结束标记
				}
				args = append(args, "object")
			case 0x05: // Null
				args = append(args, nil)
			case 0x06: // Undefined
				args = append(args, "undefined")
			case 0x08: // ECMA array
				// 跳过数组长度
				offset += 4
				args = append(args, "array")
			default:
				// 未知类型，跳过
				args = append(args, fmt.Sprintf("unknown_%02x", dataType))
			}
		}
	}

	return &AMF0Command{
		Name: commandName,
		Args: args,
	}, nil
}

// readMessage 读取RTMP消息
func (r *RTMPServer) readMessage(conn net.Conn) (*RTMPMessage, error) {
	// 读取基本头 (1 byte)
	header := make([]byte, 1)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, fmt.Errorf("failed to read basic header: %v", err)
	}

	// 解析基本头
	format := (header[0] >> 6) & 0x03
	csid := header[0] & 0x3F

	log.Printf("Debug: Basic header - format=%d, csid=%d", format, csid)

	// 读取消息头
	var msgHeader []byte
	switch format {
	case 0: // 11 bytes
		msgHeader = make([]byte, 11)
	case 1: // 7 bytes
		msgHeader = make([]byte, 7)
	case 2: // 3 bytes
		msgHeader = make([]byte, 3)
	case 3: // 0 bytes
		msgHeader = make([]byte, 0)
	}

	if len(msgHeader) > 0 {
		if _, err := io.ReadFull(conn, msgHeader); err != nil {
			return nil, fmt.Errorf("failed to read message header: %v", err)
		}
		log.Printf("Debug: Message header read: %d bytes", len(msgHeader))
	}

	// 解析消息头
	var timestamp uint32
	var messageSize uint32
	var messageID uint32

	if format <= 1 {
		if len(msgHeader) >= 3 {
			timestamp = binary.BigEndian.Uint32(append([]byte{0}, msgHeader[:3]...))
		}
		if format == 0 {
			if len(msgHeader) >= 7 {
				messageSize = binary.BigEndian.Uint32(append([]byte{0}, msgHeader[3:6]...))
				messageID = binary.BigEndian.Uint32(append([]byte{0}, msgHeader[6:9]...))
			}
		}
	}

	log.Printf("Debug: Parsed header - timestamp=%d, messageSize=%d, messageID=%d",
		timestamp, messageSize, messageID)

	// 读取消息体
	var data []byte
	if messageSize > 0 && messageSize < 1024*1024 { // 限制最大消息大小为1MB
		data = make([]byte, messageSize)

		// 设置读取超时
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := io.ReadFull(conn, data); err != nil {
			return nil, fmt.Errorf("failed to read message body: %v", err)
		}
		// 清除超时
		conn.SetReadDeadline(time.Time{})

		log.Printf("Debug: Message body read: %d bytes", len(data))
	} else if messageSize >= 1024*1024 {
		log.Printf("Warning: Message size too large: %d bytes", messageSize)
		return nil, fmt.Errorf("message size too large: %d", messageSize)
	}

	// 确定消息类型
	var typeID byte
	if len(data) > 0 {
		typeID = data[0]
	}

	log.Printf("Debug: Message type: %d", typeID)

	return &RTMPMessage{
		TypeID:      typeID,
		Timestamp:   timestamp,
		MessageID:   messageID,
		MessageSize: messageSize,
		Data:        data,
	}, nil
}

// sendConnectResponse 发送连接响应
func (r *RTMPServer) sendConnectResponse(conn net.Conn) {
	// 发送Window Acknowledgement Size
	r.sendWindowAckSize(conn, 2500000)

	// 发送Set Peer Bandwidth
	r.sendSetPeerBandwidth(conn, 2500000, 2)

	// 发送Set Chunk Size
	r.sendSetChunkSize(conn, 4096)

	// 发送_result
	r.sendResult(conn, "_result", 1, true)
}

// sendCreateStreamResponse 发送创建流响应
func (r *RTMPServer) sendCreateStreamResponse(conn net.Conn) {
	r.sendResult(conn, "_result", 2, 1.0)
}

// sendPublishResponse 发送发布响应
func (r *RTMPServer) sendPublishResponse(conn net.Conn) {
	r.sendStatus(conn, "onStatus", 0, "status", "NetStream.Publish.Start")
}

// sendPlayResponse 发送播放响应
func (r *RTMPServer) sendPlayResponse(conn net.Conn) {
	r.sendStatus(conn, "onStatus", 0, "status", "NetStream.Play.Start")
}

// sendWindowAckSize 发送窗口确认大小
func (r *RTMPServer) sendWindowAckSize(conn net.Conn, windowSize uint32) {
	msg := make([]byte, 4)
	binary.BigEndian.PutUint32(msg, windowSize)
	r.sendMessage(conn, MsgWindowAckSize, 0, CSIDControl, msg)
}

// sendSetPeerBandwidth 发送设置对等带宽
func (r *RTMPServer) sendSetPeerBandwidth(conn net.Conn, windowSize uint32, limitType byte) {
	msg := make([]byte, 5)
	binary.BigEndian.PutUint32(msg, windowSize)
	msg[4] = limitType
	r.sendMessage(conn, MsgSetPeerBandwidth, 0, CSIDControl, msg)
}

// sendSetChunkSize 发送设置块大小
func (r *RTMPServer) sendSetChunkSize(conn net.Conn, chunkSize uint32) {
	msg := make([]byte, 4)
	binary.BigEndian.PutUint32(msg, chunkSize)
	r.sendMessage(conn, MsgSetChunkSize, 0, CSIDControl, msg)
}

// sendResult 发送结果
func (r *RTMPServer) sendResult(conn net.Conn, commandName string, transactionID float64, result interface{}) {
	// 正确的AMF0编码
	data := []byte{}

	// 命令名 (String)
	data = append(data, 0x02) // String type
	// 字符串长度 (2 bytes, big-endian)
	lengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lengthBytes, uint16(len(commandName)))
	data = append(data, lengthBytes...)
	data = append(data, []byte(commandName)...)

	// 事务ID (Number)
	data = append(data, 0x00) // Number type
	// 编码number (8 bytes, big-endian double)
	numBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(numBytes, uint64(transactionID))
	data = append(data, numBytes...)

	// 结果 (Object)
	data = append(data, 0x03) // Object type
	// 对象结束标记
	data = append(data, 0x00, 0x00, 0x09) // Object end marker

	r.sendMessage(conn, MsgAMF0Command, 0, CSIDCommand, data)
}

// sendStatus 发送状态
func (r *RTMPServer) sendStatus(conn net.Conn, commandName string, transactionID float64, level, code string) {
	// 正确的AMF0编码
	data := []byte{}

	// 命令名 (String)
	data = append(data, 0x02) // String type
	// 字符串长度 (2 bytes, big-endian)
	lengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lengthBytes, uint16(len(commandName)))
	data = append(data, lengthBytes...)
	data = append(data, []byte(commandName)...)

	// 事务ID (Number)
	data = append(data, 0x00) // Number type
	// 编码number (8 bytes, big-endian double)
	numBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(numBytes, uint64(transactionID))
	data = append(data, numBytes...)

	// 属性对象 (Object)
	data = append(data, 0x03) // Object type

	// 添加level属性
	levelLengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(levelLengthBytes, uint16(len("level")))
	data = append(data, levelLengthBytes...)
	data = append(data, []byte("level")...)
	data = append(data, 0x02) // String type
	levelValueLengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(levelValueLengthBytes, uint16(len(level)))
	data = append(data, levelValueLengthBytes...)
	data = append(data, []byte(level)...)

	// 添加code属性
	codeLengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(codeLengthBytes, uint16(len("code")))
	data = append(data, codeLengthBytes...)
	data = append(data, []byte("code")...)
	data = append(data, 0x02) // String type
	codeValueLengthBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(codeValueLengthBytes, uint16(len(code)))
	data = append(data, codeValueLengthBytes...)
	data = append(data, []byte(code)...)

	// 对象结束标记
	data = append(data, 0x00, 0x00, 0x09) // Object end marker

	r.sendMessage(conn, MsgAMF0Command, 0, CSIDCommand, data)
}

// sendMessage 发送消息
func (r *RTMPServer) sendMessage(conn net.Conn, messageType byte, timestamp, messageID uint32, data []byte) {
	// 预分配足够的空间
	msg := make([]byte, 0, 12+len(data))

	// 基本头 (1 byte) - format=0, csid=messageID
	msg = append(msg, byte(messageID))

	// 消息头 (11 bytes) - format=0
	// 时间戳 (3 bytes)
	msg = append(msg, 0x00, 0x00, 0x00) // 先添加3个字节
	putUint24(msg[len(msg)-3:], timestamp)

	// 消息大小 (3 bytes)
	msg = append(msg, 0x00, 0x00, 0x00) // 先添加3个字节
	putUint24(msg[len(msg)-3:], uint32(len(data)))

	// 消息类型ID (1 byte)
	msg = append(msg, messageType)

	// 消息流ID (4 bytes) - 小端序
	msg = append(msg, 0x00, 0x00, 0x00, 0x00)

	// 消息体
	msg = append(msg, data...)

	log.Printf("Debug: Sending message - type=%d, csid=%d, size=%d, data_len=%d", messageType, messageID, len(msg), len(data))
	conn.Write(msg)
}

// createStream 创建流
func (r *RTMPServer) createStream(streamKey string, conn net.Conn) *Stream {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	stream := &Stream{
		Key:       streamKey,
		Path:      filepath.Join(r.storagePath, "live", streamKey),
		IsActive:  true,
		StartTime: time.Now(),
		conn:      conn,
	}

	r.streams[streamKey] = stream

	// 创建目录
	os.MkdirAll(stream.Path, 0755)

	// 创建FLV文件
	flvPath := filepath.Join(stream.Path, "input.flv")
	flvFile, err := os.Create(flvPath)
	if err != nil {
		log.Printf("Failed to create FLV file: %v", err)
		return nil
	}

	// 写入FLV头
	r.writeFLVHeader(flvFile)
	stream.flvFile = flvFile

	// 启动转码服务
	go r.startTranscodingService(stream)

	// 通知回调
	if r.callback != nil {
		r.callback.OnStreamStart(streamKey)
	}

	log.Printf("Stream created: %s", streamKey)
	return stream
}

// writeFLVHeader 写入FLV头
func (r *RTMPServer) writeFLVHeader(file *os.File) {
	// FLV文件头 (9 bytes)
	header := []byte{
		0x46, 0x4C, 0x56, 0x01, // "FLV" + version
		0x05,                   // flags (audio + video)
		0x00, 0x00, 0x00, 0x09, // header size
	}
	file.Write(header)
}

// writeFLVTag 写入FLV标签
func (r *RTMPServer) writeFLVTag(file *os.File, tagType byte, timestamp uint32, data []byte) {
	// 前一个标签大小 (4 bytes)
	prevTagSize := make([]byte, 4)
	binary.BigEndian.PutUint32(prevTagSize, uint32(len(data)+11))
	file.Write(prevTagSize)

	// 标签头 (11 bytes)
	tagHeader := make([]byte, 11)
	tagHeader[0] = tagType                      // 标签类型
	putUint24(tagHeader[1:], uint32(len(data))) // 数据大小
	putUint24(tagHeader[4:], timestamp)         // 时间戳
	tagHeader[7] = byte(timestamp >> 24)        // 时间戳扩展
	putUint24(tagHeader[8:], 0)                 // 流ID
	file.Write(tagHeader)

	// 标签数据
	file.Write(data)
}

// putUint24 写入24位大端序整数
func putUint24(b []byte, v uint32) {
	b[0] = byte(v >> 16)
	b[1] = byte(v >> 8)
	b[2] = byte(v)
}

// handlePublishing 处理推流
func (r *RTMPServer) handlePublishing(stream *Stream) {
	log.Printf("Started handling publishing for stream: %s", stream.Key)

	// 等待连接关闭
	<-time.After(24 * time.Hour) // 等待24小时或连接关闭

	log.Printf("Publishing ended for stream: %s", stream.Key)
	r.cleanupStream(stream)
}

// startTranscodingService 启动转码服务
func (r *RTMPServer) startTranscodingService(stream *Stream) {
	flvPath := filepath.Join(stream.Path, "input.flv")
	outputPath := filepath.Join(stream.Path, "index.m3u8")

	log.Printf("Starting transcoding service for stream %s", stream.Key)

	// 等待FLV文件生成
	go func() {
		for i := 0; i < 60; i++ { // 最多等待60秒
			if _, err := os.Stat(flvPath); err == nil {
				if stat, err := os.Stat(flvPath); err == nil && stat.Size() > 0 {
					log.Printf("FLV file ready for transcoding: %s (size: %d bytes)", flvPath, stat.Size())
					break
				}
			}
			time.Sleep(1 * time.Second)
		}

		// 启动FFmpeg转码
		args := []string{
			"-re",         // 以实时速率读取
			"-i", flvPath, // 输入FLV文件
			"-c:v", "libx264", // 视频编码器
			"-preset", "ultrafast", // 编码预设
			"-tune", "zerolatency", // 低延迟调优
			"-c:a", "aac", // 音频编码器
			"-b:v", "1000k", // 视频比特率
			"-b:a", "128k", // 音频比特率
			"-f", "hls", // 输出格式
			"-hls_time", "2", // 片段时长
			"-hls_list_size", "6", // 播放列表大小
			"-hls_flags", "delete_segments", // 删除旧片段
			"-hls_segment_filename", filepath.Join(stream.Path, "segment_%03d.ts"), // 片段文件名
			outputPath, // 输出播放列表
		}

		cmd := exec.Command("ffmpeg", args...)
		cmd.Dir = stream.Path
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			log.Printf("Failed to start FFmpeg transcoding for stream %s: %v", stream.Key, err)
			return
		}

		stream.FFmpegCmd = cmd
		log.Printf("FFmpeg transcoding started for stream %s", stream.Key)

		cmd.Wait()
		log.Printf("FFmpeg transcoding ended for stream %s", stream.Key)
	}()
}

// cleanupStream 清理流
func (r *RTMPServer) cleanupStream(stream *Stream) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	stream.IsActive = false

	// 关闭FLV文件
	if stream.flvFile != nil {
		stream.flvFile.Close()
	}

	// 停止FFmpeg进程
	if stream.FFmpegCmd != nil && stream.FFmpegCmd.Process != nil {
		stream.FFmpegCmd.Process.Kill()
	}

	// 通知回调
	if r.callback != nil {
		r.callback.OnStreamEnd(stream.Key)
	}

	log.Printf("Stream ended: %s", stream.Key)
}

// cleanupRoutine 清理协程
func (r *RTMPServer) cleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		r.mutex.Lock()
		for key, stream := range r.streams {
			if !stream.IsActive && time.Since(stream.StartTime) > 10*time.Minute {
				delete(r.streams, key)
				log.Printf("Cleaned up inactive stream: %s", key)
			}
		}
		r.mutex.Unlock()
	}
}

// GetActiveStreams 获取活跃流列表
func (r *RTMPServer) GetActiveStreams() map[string]*Stream {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	activeStreams := make(map[string]*Stream)
	for key, stream := range r.streams {
		if stream.IsActive {
			activeStreams[key] = stream
		}
	}

	return activeStreams
}

// GetStreamInfo 获取流信息
func (r *RTMPServer) GetStreamInfo(streamKey string) *Stream {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.streams[streamKey]
}
