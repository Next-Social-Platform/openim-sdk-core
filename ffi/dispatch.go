package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	sdk "github.com/openimsdk/openim-sdk-core/v3/open_im_sdk"
)

// call нь Flutter-ийн нэг MethodChannel дуудлага. Аргументыг унших дүрэм нь macOS plugin-ий
// FlutterMethodCall+Extension.swift-тэй ижил: s = мөр, js = утгыг JSON мөр болгож, raw = бүх аргумент JSON.
type call struct {
	id   int64
	raw  string
	args map[string]json.RawMessage
}

func (c *call) value(key string) (json.RawMessage, bool) {
	v, ok := c.args[key]
	if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return nil, false
	}
	return v, true
}

func (c *call) s(key string) string {
	v, ok := c.value(key)
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(v, &s) != nil {
		return ""
	}
	return s
}

func (c *call) js(key string) string {
	v, ok := c.value(key)
	if !ok {
		return ""
	}
	return string(v)
}

// scalar нь тоо/bool/мөр утгыг хашилтгүй текстээр буцаана.
func (c *call) scalar(key string) string {
	v, ok := c.value(key)
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(string(v))
}

func (c *call) f64(key string) float64 {
	f, _ := strconv.ParseFloat(c.scalar(key), 64)
	return f
}

func (c *call) i64(key string) int64 {
	t := c.scalar(key)
	if i, err := strconv.ParseInt(t, 10, 64); err == nil {
		return i
	}
	f, _ := strconv.ParseFloat(t, 64)
	return int64(f)
}

func (c *call) i32(key string) int32 { return int32(c.i64(key)) }
func (c *call) i(key string) int     { return int(c.i64(key)) }

func (c *call) b(key string) bool {
	switch t := strings.ToLower(c.scalar(key)); t {
	case "", "false", "0", "no", "n":
		return false
	case "true", "yes", "y":
		return true
	default:
		f, err := strconv.ParseFloat(t, 64)
		return err == nil && f != 0
	}
}

func (c *call) op() string       { return c.s("operationID") }
func (c *call) cb() baseCallback { return baseCallback{id: c.id} }
func (c *call) ret(data any)     { reply(c.id, data) }

// sendCb нь илгээлтийн явцыг мессежийн clientMsgID-тай нь мэдэгдэх callback.
func (c *call) sendCb() baseCallback {
	var msg struct {
		ClientMsgID string `json:"clientMsgID"`
	}
	if v, ok := c.value("message"); ok {
		_ = json.Unmarshal(v, &msg)
	}
	return baseCallback{id: c.id, clientMsgID: msg.ClientMsgID}
}

const applicationListReq = `{"handleResults":[],"offset":0,"count":100}`

func dispatch(id int64, method string, rawArgs json.RawMessage) {
	c := &call{id: id, raw: string(rawArgs)}
	if len(rawArgs) > 0 {
		_ = json.Unmarshal(rawArgs, &c.args)
	}
	h, ok := handlers[method]
	if !ok {
		replyError(id, "notImplemented", method)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			replyError(id, "panic", fmt.Sprint(r))
		}
	}()
	h(c)
}

var handlers = map[string]func(c *call){
	// ---- imManager
	"initSDK":   func(c *call) { c.ret(sdk.InitSDK(connListener{}, c.op(), c.raw)) },
	"unInitSDK": func(c *call) { sdk.UnInitSDK(c.op()); c.ret(nil) },
	"login":     func(c *call) { sdk.Login(c.cb(), c.op(), c.s("userID"), c.s("token")) },
	"logout":    func(c *call) { sdk.Logout(c.cb(), c.op()) },
	"getLoginStatus": func(c *call) {
		c.ret(sdk.GetLoginStatus(c.op()))
	},
	"uploadFile": func(c *call) {
		sdk.UploadFile(c.cb(), c.op(), c.raw, uploadFileListener{id: c.s("id")})
	},
	"uploadLogs": func(c *call) {
		sdk.UploadLogs(c.cb(), c.op(), c.i("line"), c.s("ex"), uploadLogsListener{})
	},
	"logs": func(c *call) {
		sdk.Logs(c.cb(), c.op(), c.i("logLevel"), c.s("file"), c.i("line"), c.s("msgs"), c.s("err"), c.s("keyAndValue"))
	},
	"updateFcmToken": func(c *call) {
		sdk.UpdateFcmToken(c.cb(), c.op(), c.s("fcmToken"), c.i64("expireTime"))
	},
	"setAppBackgroundStatus": func(c *call) {
		sdk.SetAppBackgroundStatus(c.cb(), c.op(), c.b("isBackground"))
	},
	"networkStatusChanged": func(c *call) { sdk.NetworkStatusChanged(c.cb(), c.op()) },

	// ---- userManager
	"setUserListener": func(c *call) { sdk.SetUserListener(userListener{}); c.ret(nil) },
	"getUsersInfo":    func(c *call) { sdk.GetUsersInfo(c.cb(), c.op(), c.js("userIDList")) },
	"setSelfInfo":     func(c *call) { sdk.SetSelfInfo(c.cb(), c.op(), c.raw) },
	"getSelfUserInfo": func(c *call) { sdk.GetSelfUserInfo(c.cb(), c.op()) },
	"subscribeUsersStatus": func(c *call) {
		sdk.SubscribeUsersStatus(c.cb(), c.op(), c.js("userIDs"))
	},
	"unsubscribeUsersStatus": func(c *call) {
		sdk.UnsubscribeUsersStatus(c.cb(), c.op(), c.js("userIDs"))
	},
	"getSubscribeUsersStatus": func(c *call) { sdk.GetSubscribeUsersStatus(c.cb(), c.op()) },
	"getUserStatus":           func(c *call) { sdk.GetUserStatus(c.cb(), c.op(), c.js("userIDs")) },

	// ---- conversationManager
	"setConversationListener": func(c *call) {
		sdk.SetConversationListener(conversationListener{})
		c.ret(nil)
	},
	"changeInputStates": func(c *call) {
		sdk.ChangeInputStates(c.cb(), c.op(), c.s("conversationID"), c.b("focus"))
	},
	"clearConversationAndDeleteAllMsg": func(c *call) {
		sdk.ClearConversationAndDeleteAllMsg(c.cb(), c.op(), c.s("conversationID"))
	},
	"deleteConversationAndDeleteAllMsg": func(c *call) {
		sdk.DeleteConversationAndDeleteAllMsg(c.cb(), c.op(), c.s("conversationID"))
	},
	"getAllConversationList": func(c *call) { sdk.GetAllConversationList(c.cb(), c.op()) },
	"getAtAllTag":            func(c *call) { c.ret(sdk.GetAtAllTag(c.op())) },
	"getConversationIDBySessionType": func(c *call) {
		c.ret(sdk.GetConversationIDBySessionType(c.op(), c.s("sourceID"), c.i("sessionType")))
	},
	"getConversationListSplit": func(c *call) {
		sdk.GetConversationListSplit(c.cb(), c.op(), c.i("offset"), c.i("count"))
	},
	"getInputStates": func(c *call) {
		sdk.GetInputStates(c.cb(), c.op(), c.s("conversationID"), c.s("userID"))
	},
	"getMultipleConversation": func(c *call) {
		sdk.GetMultipleConversation(c.cb(), c.op(), c.js("conversationIDList"))
	},
	"getOneConversation": func(c *call) {
		sdk.GetOneConversation(c.cb(), c.op(), c.i32("sessionType"), c.s("sourceID"))
	},
	"getTotalUnreadMsgCount": func(c *call) { sdk.GetTotalUnreadMsgCount(c.cb(), c.op()) },
	"hideAllConversations":   func(c *call) { sdk.HideAllConversations(c.cb(), c.op()) },
	"hideConversation": func(c *call) {
		sdk.HideConversation(c.cb(), c.op(), c.s("conversationID"))
	},
	"markConversationMessageAsRead": func(c *call) {
		sdk.MarkConversationMessageAsRead(c.cb(), c.op(), c.s("conversationID"))
	},
	"searchConversation":  func(c *call) { sdk.SearchConversation(c.cb(), c.op(), c.s("name")) },
	"searchConversations": func(c *call) { sdk.SearchConversation(c.cb(), c.op(), c.s("name")) },
	"setConversationDraft": func(c *call) {
		sdk.SetConversationDraft(c.cb(), c.op(), c.s("conversationID"), c.s("draftText"))
	},
	"setConversation": func(c *call) {
		sdk.SetConversation(c.cb(), c.op(), c.s("conversationID"), c.js("req"))
	},

	// ---- messageManager
	"setAdvancedMsgListener": func(c *call) {
		sdk.SetAdvancedMsgListener(advancedMsgListener{id: c.s("id")})
		c.ret(nil)
	},
	"setCustomBusinessListener": func(c *call) {
		sdk.SetCustomBusinessListener(customBusinessListener{})
		c.ret(nil)
	},
	"sendMessage": func(c *call) {
		sdk.SendMessage(c.sendCb(), c.op(), c.js("message"), c.s("userID"), c.s("groupID"), c.js("offlinePushInfo"), c.b("isOnlineOnly"))
	},
	"sendMessageNotOss": func(c *call) {
		sdk.SendMessageNotOss(c.sendCb(), c.op(), c.js("message"), c.s("userID"), c.s("groupID"), c.js("offlinePushInfo"), c.b("isOnlineOnly"))
	},
	"revokeMessage": func(c *call) {
		sdk.RevokeMessage(c.cb(), c.op(), c.s("conversationID"), c.s("clientMsgID"))
	},
	"deleteMessageFromLocalStorage": func(c *call) {
		sdk.DeleteMessageFromLocalStorage(c.cb(), c.op(), c.s("conversationID"), c.s("clientMsgID"))
	},
	"deleteMessageFromLocalAndSvr": func(c *call) {
		sdk.DeleteMessage(c.cb(), c.op(), c.s("conversationID"), c.s("clientMsgID"))
	},
	"deleteAllMsgFromLocal":       func(c *call) { sdk.DeleteAllMsgFromLocal(c.cb(), c.op()) },
	"deleteAllMsgFromLocalAndSvr": func(c *call) { sdk.DeleteAllMsgFromLocalAndSvr(c.cb(), c.op()) },
	"insertSingleMessageToLocalStorage": func(c *call) {
		sdk.InsertSingleMessageToLocalStorage(c.cb(), c.op(), c.js("message"), c.s("receiverID"), c.s("senderID"))
	},
	"insertGroupMessageToLocalStorage": func(c *call) {
		sdk.InsertGroupMessageToLocalStorage(c.cb(), c.op(), c.js("message"), c.s("groupID"), c.s("senderID"))
	},
	"markMessagesAsReadByMsgID": func(c *call) {
		sdk.MarkMessagesAsReadByMsgID(c.cb(), c.op(), c.s("conversationID"), c.js("messageIDList"))
	},
	"typingStatusUpdate": func(c *call) {
		sdk.TypingStatusUpdate(c.cb(), c.op(), c.s("userID"), c.s("msgTip"))
	},
	"createTextMessage": func(c *call) { c.ret(sdk.CreateTextMessage(c.op(), c.s("text"))) },
	"createReactionMessage": func(c *call) {
		c.ret(sdk.CreateReactionMessage(c.op(), c.s("clientMsgID"), c.s("reaction"), c.i32("status")))
	},
	"createTextAtMessage": func(c *call) {
		c.ret(sdk.CreateTextAtMessage(c.op(), c.s("text"), c.js("atUserIDList"), c.js("atUserInfoList"), c.js("quoteMessage")))
	},
	"createImageMessage": func(c *call) { c.ret(sdk.CreateImageMessage(c.op(), c.s("imagePath"))) },
	"createImageMessageFromFullPath": func(c *call) {
		c.ret(sdk.CreateImageMessageFromFullPath(c.op(), c.s("imagePath")))
	},
	"createSoundMessage": func(c *call) {
		c.ret(sdk.CreateSoundMessage(c.op(), c.s("soundPath"), c.i64("duration")))
	},
	"createSoundMessageFromFullPath": func(c *call) {
		c.ret(sdk.CreateSoundMessageFromFullPath(c.op(), c.s("soundPath"), c.i64("duration")))
	},
	"createVideoMessage": func(c *call) {
		c.ret(sdk.CreateVideoMessage(c.op(), c.s("videoPath"), c.s("videoType"), c.i64("duration"), c.s("snapshotPath")))
	},
	"createVideoMessageFromFullPath": func(c *call) {
		c.ret(sdk.CreateVideoMessageFromFullPath(c.op(), c.s("videoPath"), c.s("videoType"), c.i64("duration"), c.s("snapshotPath")))
	},
	"createFileMessage": func(c *call) {
		c.ret(sdk.CreateFileMessage(c.op(), c.s("filePath"), c.s("fileName")))
	},
	"createFileMessageFromFullPath": func(c *call) {
		c.ret(sdk.CreateFileMessageFromFullPath(c.op(), c.s("filePath"), c.s("fileName")))
	},
	"createMergerMessage": func(c *call) {
		c.ret(sdk.CreateMergerMessage(c.op(), c.js("messageList"), c.s("title"), c.js("summaryList")))
	},
	"createForwardMessage": func(c *call) { c.ret(sdk.CreateForwardMessage(c.op(), c.js("message"))) },
	"createLocationMessage": func(c *call) {
		c.ret(sdk.CreateLocationMessage(c.op(), c.s("description"), c.f64("longitude"), c.f64("latitude")))
	},
	"createCustomMessage": func(c *call) {
		c.ret(sdk.CreateCustomMessage(c.op(), c.s("data"), c.s("extension"), c.s("description")))
	},
	"createQuoteMessage": func(c *call) {
		c.ret(sdk.CreateQuoteMessage(c.op(), c.s("quoteText"), c.js("quoteMessage")))
	},
	"createCardMessage": func(c *call) { c.ret(sdk.CreateCardMessage(c.op(), c.js("cardMessage"))) },
	"createFaceMessage": func(c *call) {
		c.ret(sdk.CreateFaceMessage(c.op(), c.i("index"), c.s("data")))
	},
	"createAdvancedTextMessage": func(c *call) {
		c.ret(sdk.CreateAdvancedTextMessage(c.op(), c.s("text"), c.js("richMessageInfoList")))
	},
	"createAdvancedQuoteMessage": func(c *call) {
		c.ret(sdk.CreateAdvancedQuoteMessage(c.op(), c.s("quoteText"), c.js("quoteMessage"), c.js("richMessageInfoList")))
	},
	"createImageMessageByURL": func(c *call) {
		c.ret(sdk.CreateImageMessageByURL(c.op(), c.s("sourcePath"), c.js("sourcePicture"), c.js("bigPicture"), c.js("snapshotPicture")))
	},
	"createSoundMessageByURL": func(c *call) {
		c.ret(sdk.CreateSoundMessageByURL(c.op(), c.js("soundElem")))
	},
	"createVideoMessageByURL": func(c *call) {
		c.ret(sdk.CreateVideoMessageByURL(c.op(), c.js("videoElem")))
	},
	"createFileMessageByURL": func(c *call) {
		c.ret(sdk.CreateFileMessageByURL(c.op(), c.js("fileElem")))
	},
	"searchLocalMessages": func(c *call) { sdk.SearchLocalMessages(c.cb(), c.op(), c.js("filter")) },
	"getAdvancedHistoryMessageList": func(c *call) {
		sdk.GetAdvancedHistoryMessageList(c.cb(), c.op(), c.raw)
	},
	"getAdvancedHistoryMessageListReverse": func(c *call) {
		sdk.GetAdvancedHistoryMessageListReverse(c.cb(), c.op(), c.raw)
	},
	"findMessageList": func(c *call) { sdk.FindMessageList(c.cb(), c.op(), c.js("searchParams")) },
	"setMessageLocalEx": func(c *call) {
		sdk.SetMessageLocalEx(c.cb(), c.op(), c.s("conversationID"), c.s("clientMsgID"), c.s("localEx"))
	},
	"setAppBadge": func(c *call) { sdk.SetAppBadge(c.cb(), c.op(), c.i32("count")) },

	// ---- groupManager
	"setGroupListener": func(c *call) { sdk.SetGroupListener(groupListener{}); c.ret(nil) },
	"acceptGroupApplication": func(c *call) {
		sdk.AcceptGroupApplication(c.cb(), c.op(), c.s("groupID"), c.s("userID"), c.s("handleMsg"))
	},
	"refuseGroupApplication": func(c *call) {
		sdk.RefuseGroupApplication(c.cb(), c.op(), c.s("groupID"), c.s("userID"), c.s("handleMsg"))
	},
	"changeGroupMemberMute": func(c *call) {
		sdk.ChangeGroupMemberMute(c.cb(), c.op(), c.s("groupID"), c.s("userID"), c.i("seconds"))
	},
	"changeGroupMute": func(c *call) {
		sdk.ChangeGroupMute(c.cb(), c.op(), c.s("groupID"), c.b("mute"))
	},
	"createGroup":  func(c *call) { sdk.CreateGroup(c.cb(), c.op(), c.raw) },
	"dismissGroup": func(c *call) { sdk.DismissGroup(c.cb(), c.op(), c.s("groupID")) },
	"getGroupApplicationListAsApplicant": func(c *call) {
		sdk.GetGroupApplicationListAsApplicant(c.cb(), c.op(), applicationListReq)
	},
	"getGroupApplicationListAsRecipient": func(c *call) {
		sdk.GetGroupApplicationListAsRecipient(c.cb(), c.op(), applicationListReq)
	},
	"getGroupMemberList": func(c *call) {
		sdk.GetGroupMemberList(c.cb(), c.op(), c.s("groupID"), c.i32("filter"), c.i32("offset"), c.i32("count"))
	},
	"getGroupMemberListByJoinTimeFilter": func(c *call) {
		sdk.GetGroupMemberListByJoinTimeFilter(c.cb(), c.op(), c.s("groupID"), c.i32("offset"), c.i32("count"), c.i64("joinTimeBegin"), c.i64("joinTimeEnd"), c.js("excludeUserIDList"))
	},
	"getGroupMemberOwnerAndAdmin": func(c *call) {
		sdk.GetGroupMemberOwnerAndAdmin(c.cb(), c.op(), c.s("groupID"))
	},
	"getGroupMembersInfo": func(c *call) {
		sdk.GetSpecifiedGroupMembersInfo(c.cb(), c.op(), c.s("groupID"), c.js("userIDList"))
	},
	"getGroupsInfo": func(c *call) {
		sdk.GetSpecifiedGroupsInfo(c.cb(), c.op(), c.js("groupIDList"))
	},
	"getJoinedGroupList": func(c *call) { sdk.GetJoinedGroupList(c.cb(), c.op()) },
	"getJoinedGroupListPage": func(c *call) {
		sdk.GetJoinedGroupListPage(c.cb(), c.op(), c.i32("offset"), c.i32("count"))
	},
	"getUsersInGroup": func(c *call) {
		sdk.GetUsersInGroup(c.cb(), c.op(), c.s("groupID"), c.js("userIDs"))
	},
	"inviteUserToGroup": func(c *call) {
		sdk.InviteUserToGroup(c.cb(), c.op(), c.s("groupID"), c.s("reason"), c.js("userIDList"))
	},
	"isJoinGroup": func(c *call) { sdk.IsJoinGroup(c.cb(), c.op(), c.s("groupID")) },
	"joinGroup": func(c *call) {
		sdk.JoinGroup(c.cb(), c.op(), c.s("groupID"), c.s("reason"), c.i32("joinSource"), c.js("ex"))
	},
	"kickGroupMember": func(c *call) {
		sdk.KickGroupMember(c.cb(), c.op(), c.s("groupID"), c.s("reason"), c.js("userIDList"))
	},
	"quitGroup": func(c *call) { sdk.QuitGroup(c.cb(), c.op(), c.s("groupID")) },
	"searchGroupMembers": func(c *call) {
		sdk.SearchGroupMembers(c.cb(), c.op(), c.js("searchParam"))
	},
	"searchGroups": func(c *call) { sdk.SearchGroups(c.cb(), c.op(), c.js("searchParam")) },
	"setGroupInfo": func(c *call) { sdk.SetGroupInfo(c.cb(), c.op(), c.js("groupInfo")) },
	"setGroupMemberInfo": func(c *call) {
		sdk.SetGroupMemberInfo(c.cb(), c.op(), c.js("info"))
	},
	"transferGroupOwner": func(c *call) {
		sdk.TransferGroupOwner(c.cb(), c.op(), c.s("groupID"), c.s("userID"))
	},

	// ---- friendshipManager
	"setFriendListener": func(c *call) { sdk.SetFriendListener(friendListener{}); c.ret(nil) },
	"acceptFriendApplication": func(c *call) {
		sdk.AcceptFriendApplication(c.cb(), c.op(), c.raw)
	},
	"refuseFriendApplication": func(c *call) {
		sdk.RefuseFriendApplication(c.cb(), c.op(), c.raw)
	},
	"addBlacklist": func(c *call) { sdk.AddBlack(c.cb(), c.op(), c.s("userID"), c.s("ex")) },
	"addFriend":    func(c *call) { sdk.AddFriend(c.cb(), c.op(), c.raw) },
	"checkFriend":  func(c *call) { sdk.CheckFriend(c.cb(), c.op(), c.js("userIDList")) },
	"deleteFriend": func(c *call) { sdk.DeleteFriend(c.cb(), c.op(), c.s("userID")) },
	"getBlacklist": func(c *call) { sdk.GetBlackList(c.cb(), c.op()) },
	"getFriendApplicationListAsApplicant": func(c *call) {
		sdk.GetFriendApplicationListAsApplicant(c.cb(), c.op(), applicationListReq)
	},
	"getFriendApplicationListAsRecipient": func(c *call) {
		sdk.GetFriendApplicationListAsRecipient(c.cb(), c.op(), applicationListReq)
	},
	"getFriendList": func(c *call) { sdk.GetFriendList(c.cb(), c.op(), c.b("filterBlack")) },
	"getFriendListPage": func(c *call) {
		sdk.GetFriendListPage(c.cb(), c.op(), c.i32("offset"), c.i32("count"), c.b("filterBlack"))
	},
	"getFriendsInfo": func(c *call) {
		sdk.GetSpecifiedFriendsInfo(c.cb(), c.op(), c.js("userIDList"), c.b("filterBlack"))
	},
	"removeBlacklist": func(c *call) { sdk.RemoveBlack(c.cb(), c.op(), c.s("userID")) },
	"searchFriends":   func(c *call) { sdk.SearchFriends(c.cb(), c.op(), c.js("searchParam")) },
	"updateFriends":   func(c *call) { sdk.UpdateFriends(c.cb(), c.op(), c.js("req")) },
}
