// Package main нь SDK-г C shared library (Windows: openim_sdk_ffi.dll) болгож гаргана.
// gomobile нь desktop Windows-ийг дэмждэггүй тул open-im-sdk-flutter-ийн Windows хувилбар
// энэ library-г Dart FFI-аар дуудна. Build: `make flutter-windows` эсвэл scripts/build_windows.ps1.
//
// Протокол (бүгд UTF-8 JSON мөр):
//
//	OpenIMInvoke({"id":1,"method":"login","args":{...}})   — Flutter MethodChannel-ийн дуудлагатай ижил
//	callback({"id":1,"data":...})                          — амжилттай хариу
//	callback({"id":1,"errCode":"10001","errMsg":"..."})    — алдаа
//	callback({"method":"connectListener","type":"onConnecting","data":...}) — listener event
//
// callback-д өгсөн мөрийг хүлээн авагч OpenIMFree-ээр чөлөөлнө.
package main

/*
#include <stdlib.h>

typedef void (*openim_callback)(char *json);
*/
import "C"

import (
	"encoding/json"
	"unsafe"
)

//export OpenIMSetCallback
func OpenIMSetCallback(cb C.openim_callback) {
	setCallback(cb)
}

//export OpenIMInvoke
func OpenIMInvoke(request *C.char) {
	var req struct {
		ID     int64           `json:"id"`
		Method string          `json:"method"`
		Args   json.RawMessage `json:"args"`
	}
	if err := json.Unmarshal([]byte(C.GoString(request)), &req); err != nil {
		return
	}
	dispatch(req.ID, req.Method, req.Args)
}

//export OpenIMFree
func OpenIMFree(p *C.char) {
	C.free(unsafe.Pointer(p))
}

func main() {}
