package errcode

import "net/http"

// 1xxx: common errors.
var (
	ErrBadRequest   = New(http.StatusBadRequest, 1001, "请求参数错误")
	ErrUnauthorized = New(http.StatusUnauthorized, 1002, "未授权")
	ErrForbidden    = New(http.StatusForbidden, 1003, "无权访问")
	ErrNotFound     = New(http.StatusNotFound, 1004, "资源不存在")
	ErrInternal     = New(http.StatusInternalServerError, 1005, "服务器内部错误")
)

// 2xxx: authentication errors.
var (
	ErrWrongPassword = New(http.StatusUnauthorized, 2001, "密码错误")
	ErrTokenExpired  = New(http.StatusUnauthorized, 2002, "token已过期")
	ErrTokenInvalid  = New(http.StatusUnauthorized, 2003, "token无效")
	ErrUserDisabled  = New(http.StatusForbidden, 2004, "用户已禁用")
)

// 3xxx: user / role / menu errors.
var (
	ErrUserNotFound = New(http.StatusNotFound, 3001, "用户不存在")
	ErrUserExists   = New(http.StatusConflict, 3002, "用户已存在")
	ErrRoleNotFound = New(http.StatusNotFound, 3003, "角色不存在")
	ErrRoleInUse    = New(http.StatusConflict, 3004, "角色使用中，无法删除")
	ErrMenuNotFound = New(http.StatusNotFound, 3005, "菜单不存在")
)

// 4xxx: video errors.
var (
	ErrVideoNotFound    = New(http.StatusNotFound, 4001, "视频不存在")
	ErrInvalidVideoStat = New(http.StatusBadRequest, 4002, "视频状态无效")
	ErrPresignFailed    = New(http.StatusInternalServerError, 4003, "预签名生成失败")
)

// 5xxx: review errors.
var (
	ErrReviewNotFound  = New(http.StatusNotFound, 5001, "审核任务不存在")
	ErrAlreadyReviewed = New(http.StatusConflict, 5002, "已审核，不可重复操作")
)

// 6xxx: creator errors.
var (
	ErrCreatorNotFound = New(http.StatusNotFound, 6001, "创作者不存在")
	ErrCreatorBanned   = New(http.StatusForbidden, 6002, "创作者已封禁")
)
