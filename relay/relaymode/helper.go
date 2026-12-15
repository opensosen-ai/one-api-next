package relaymode

import "strings"

func GetByPath(path string) int {
	relayMode := Unknown
	if path == "/v1/responses" {
		relayMode = Responses
	} else if path == "/v1/messages" {
		relayMode = Messages
	} else if strings.HasPrefix(path, "/v1/chat/completions") {
		relayMode = ChatCompletions
	} else if strings.HasPrefix(path, "/v1/completions") {
		relayMode = Completions
	} else if strings.HasPrefix(path, "/v1/embeddings") {
		relayMode = Embeddings
	} else if strings.HasSuffix(path, "embeddings") {
		relayMode = Embeddings
	} else if strings.HasPrefix(path, "/v1/moderations") {
		relayMode = Moderations
	} else if strings.HasPrefix(path, "/v1/images/generations") {
		relayMode = ImagesGenerations
	} else if strings.HasPrefix(path, "/v1/edits") {
		relayMode = Edits
	} else if strings.HasPrefix(path, "/v1/audio/speech") {
		relayMode = AudioSpeech
	} else if strings.HasPrefix(path, "/v1/audio/transcriptions") {
		relayMode = AudioTranscription
	} else if strings.HasPrefix(path, "/v1/audio/translations") {
		relayMode = AudioTranslation
	} else if strings.HasPrefix(path, "/v1/oneapi/proxy") {
		relayMode = Proxy
	}
	return relayMode
}

// ProtocolName 返回入站协议的可读名称（用于日志展示）。
// Return a human-readable inbound protocol name for log display.
// 版本: v0.0.25
// 日期: 2026-12-15
func ProtocolName(mode int) string {
	switch mode {
	case ChatCompletions:
		return "chat.completions"
	case Completions:
		return "completions"
	case Embeddings:
		return "embeddings"
	case Moderations:
		return "moderations"
	case ImagesGenerations:
		return "images.generations"
	case Edits:
		return "edits"
	case AudioSpeech:
		return "audio.speech"
	case AudioTranscription:
		return "audio.transcriptions"
	case AudioTranslation:
		return "audio.translations"
	case Proxy:
		return "proxy"
	case Responses:
		return "responses"
	case Messages:
		return "messages"
	}
	return "unknown"
}
