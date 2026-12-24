package main

// Listener-ууд: event-ийн нэр, хэлбэр нь open-im-sdk-flutter-ийн iOS/macOS plugin-тай яг ижил.

type connListener struct{}

func (connListener) OnConnecting()     { emit("connectListener", "onConnecting", nil) }
func (connListener) OnConnectSuccess() { emit("connectListener", "onConnectSuccess", nil) }
func (connListener) OnConnectFailed(errCode int32, errMsg string) {
	send(map[string]any{"method": "connectListener", "type": "onConnectFailed", "errCode": errCode, "errMsg": errMsg})
}
func (connListener) OnKickedOffline()    { emit("connectListener", "onKickedOffline", nil) }
func (connListener) OnUserTokenExpired() { emit("connectListener", "onUserTokenExpired", nil) }
func (connListener) OnUserTokenInvalid(errMsg string) {
	send(map[string]any{"method": "connectListener", "type": "onUserTokenInvalid", "errMsg": errMsg})
}

type userListener struct{}

func (userListener) OnSelfInfoUpdated(s string)   { emit("userListener", "onSelfInfoUpdated", s) }
func (userListener) OnUserStatusChanged(s string) { emit("userListener", "onUserStatusChanged", s) }

type conversationListener struct{}

const convL = "conversationListener"

func (conversationListener) OnSyncServerStart(reinstalled bool) {
	emit(convL, "onSyncServerStart", reinstalled)
}
func (conversationListener) OnSyncServerFinish(reinstalled bool) {
	emit(convL, "onSyncServerFinish", reinstalled)
}
func (conversationListener) OnSyncServerProgress(progress int) {
	emit(convL, "onSyncServerProgress", progress)
}
func (conversationListener) OnSyncServerFailed(reinstalled bool) {
	emit(convL, "onSyncServerFailed", reinstalled)
}
func (conversationListener) OnNewConversation(s string)     { emit(convL, "onNewConversation", s) }
func (conversationListener) OnConversationChanged(s string) { emit(convL, "onConversationChanged", s) }
func (conversationListener) OnTotalUnreadMessageCountChanged(count int32) {
	emit(convL, "onTotalUnreadMessageCountChanged", count)
}
func (conversationListener) OnConversationUserInputStatusChanged(s string) {
	emit(convL, "onConversationUserInputStatusChanged", s)
}

type advancedMsgListener struct{ id string }

func (l advancedMsgListener) emit(typ, key, value string) {
	emit("advancedMsgListener", typ, map[string]any{"id": l.id, key: value})
}
func (l advancedMsgListener) OnRecvNewMessage(s string) { l.emit("onRecvNewMessage", "message", s) }
func (l advancedMsgListener) OnRecvC2CReadReceipt(s string) {
	l.emit("onRecvC2CReadReceipt", "msgReceiptList", s)
}
func (l advancedMsgListener) OnNewRecvMessageRevoked(s string) {
	l.emit("onNewRecvMessageRevoked", "messageRevoked", s)
}
func (l advancedMsgListener) OnRecvOfflineNewMessage(s string) {
	l.emit("onRecvOfflineNewMessage", "message", s)
}
func (l advancedMsgListener) OnMsgDeleted(s string) { l.emit("onMsgDeleted", "message", s) }
func (l advancedMsgListener) OnRecvOnlineOnlyMessage(s string) {
	l.emit("onRecvOnlineOnlyMessage", "message", s)
}

type customBusinessListener struct{}

func (customBusinessListener) OnRecvCustomBusinessMessage(s string) {
	emit("customBusinessListener", "onRecvCustomBusinessMessage", s)
}

type groupListener struct{}

const groupL = "groupListener"

func (groupListener) OnJoinedGroupAdded(s string)      { emit(groupL, "onJoinedGroupAdded", s) }
func (groupListener) OnJoinedGroupDeleted(s string)    { emit(groupL, "onJoinedGroupDeleted", s) }
func (groupListener) OnGroupMemberAdded(s string)      { emit(groupL, "onGroupMemberAdded", s) }
func (groupListener) OnGroupMemberDeleted(s string)    { emit(groupL, "onGroupMemberDeleted", s) }
func (groupListener) OnGroupApplicationAdded(s string) { emit(groupL, "onGroupApplicationAdded", s) }
func (groupListener) OnGroupApplicationDeleted(s string) {
	emit(groupL, "onGroupApplicationDeleted", s)
}
func (groupListener) OnGroupInfoChanged(s string)       { emit(groupL, "onGroupInfoChanged", s) }
func (groupListener) OnGroupDismissed(s string)         { emit(groupL, "onGroupDismissed", s) }
func (groupListener) OnGroupMemberInfoChanged(s string) { emit(groupL, "onGroupMemberInfoChanged", s) }
func (groupListener) OnGroupApplicationAccepted(s string) {
	emit(groupL, "onGroupApplicationAccepted", s)
}
func (groupListener) OnGroupApplicationRejected(s string) {
	emit(groupL, "onGroupApplicationRejected", s)
}

type friendListener struct{}

const friendL = "friendListener"

func (friendListener) OnFriendApplicationAdded(s string) {
	emit(friendL, "onFriendApplicationAdded", s)
}
func (friendListener) OnFriendApplicationDeleted(s string) {
	emit(friendL, "onFriendApplicationDeleted", s)
}
func (friendListener) OnFriendApplicationAccepted(s string) {
	emit(friendL, "onFriendApplicationAccepted", s)
}
func (friendListener) OnFriendApplicationRejected(s string) {
	emit(friendL, "onFriendApplicationRejected", s)
}
func (friendListener) OnFriendAdded(s string)       { emit(friendL, "onFriendAdded", s) }
func (friendListener) OnFriendDeleted(s string)     { emit(friendL, "onFriendDeleted", s) }
func (friendListener) OnFriendInfoChanged(s string) { emit(friendL, "onFriendInfoChanged", s) }
func (friendListener) OnBlackAdded(s string)        { emit(friendL, "onBlackAdded", s) }
func (friendListener) OnBlackDeleted(s string)      { emit(friendL, "onBlackDeleted", s) }

type uploadFileListener struct{ id string }

func (l uploadFileListener) emit(typ string, values map[string]any) {
	values["id"] = l.id
	emit("uploadFileListener", typ, values)
}
func (l uploadFileListener) Open(size int64) { l.emit("open", map[string]any{"size": size}) }
func (l uploadFileListener) PartSize(partSize int64, num int) {
	l.emit("partSize", map[string]any{"partSize": partSize, "num": num})
}
func (l uploadFileListener) HashPartProgress(index int, size int64, partHash string) {
	l.emit("hashPartProgress", map[string]any{"index": index, "size": size, "partHash": partHash})
}
func (l uploadFileListener) HashPartComplete(partsHash string, fileHash string) {
	l.emit("hashPartComplete", map[string]any{"partHash": partsHash, "fileHash": fileHash})
}
func (l uploadFileListener) UploadID(uploadID string) {
	l.emit("uploadID", map[string]any{"uploadID": uploadID})
}
func (l uploadFileListener) UploadPartComplete(index int, partSize int64, partHash string) {
	l.emit("uploadPartComplete", map[string]any{"index": index, "partSize": partSize, "partHash": partHash})
}
func (l uploadFileListener) UploadComplete(fileSize int64, streamSize int64, storageSize int64) {
	l.emit("uploadProgress", map[string]any{"fileSize": fileSize, "streamSize": streamSize, "storageSize": storageSize})
}
func (l uploadFileListener) Complete(size int64, url string, typ int) {
	l.emit("complete", map[string]any{"size": size, "url": url, "type": typ})
}

type uploadLogsListener struct{}

func (uploadLogsListener) OnProgress(current int64, size int64) {
	emit("uploadLogsListener", "onProgress", map[string]any{"current": current, "size": size})
}
