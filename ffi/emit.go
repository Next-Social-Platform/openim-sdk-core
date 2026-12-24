package main

/*
#include <stdlib.h>

typedef void (*openim_callback)(char *json);

static void openim_call(openim_callback cb, char *json) { cb(json); }
*/
import "C"

import (
	"encoding/json"
	"strconv"
	"sync"
)

var (
	callbackMu sync.RWMutex
	callback   C.openim_callback
)

func setCallback(cb C.openim_callback) {
	callbackMu.Lock()
	callback = cb
	callbackMu.Unlock()
}

// send нь v-г JSON болгож host руу дамжуулна. Мөрийг host OpenIMFree-ээр чөлөөлнө.
func send(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	callbackMu.RLock()
	cb := callback
	callbackMu.RUnlock()
	if cb == nil {
		return
	}
	C.openim_call(cb, C.CString(string(b)))
}

func reply(id int64, data any) {
	send(map[string]any{"id": id, "data": data})
}

func replyError(id int64, errCode string, errMsg string) {
	send(map[string]any{"id": id, "errCode": errCode, "errMsg": errMsg})
}

// emit нь listener-ийн event (iOS/macOS plugin-ий CommonUtil.emitEvent-тэй ижил хэлбэр).
func emit(method, typ string, data any) {
	send(map[string]any{"method": method, "type": typ, "data": data})
}

// baseCallback нь open_im_sdk_callback.Base ба SendMsgCallBack-ийг хэрэгжүүлнэ.
type baseCallback struct {
	id          int64
	clientMsgID string
}

func (c baseCallback) OnError(errCode int32, errMsg string) {
	replyError(c.id, strconv.Itoa(int(errCode)), errMsg)
}

func (c baseCallback) OnSuccess(data string) { reply(c.id, data) }

func (c baseCallback) OnProgress(progress int) {
	emit("msgSendProgressListener", "onProgress", map[string]any{"clientMsgID": c.clientMsgID, "progress": progress})
}
