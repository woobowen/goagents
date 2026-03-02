package api

func messageForKey(key string) string {
	if msg, ok := zhCNMessages[key]; ok {
		return msg
	}
	if msg, ok := zhCNMessages[errInternal]; ok {
		return msg
	}
	return key
}
