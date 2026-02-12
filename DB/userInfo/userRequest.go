package userInfo

type UserRequest struct {
	UserInfo    User   `json:"userInfo"`
	RequestType string `json:"requestType"`
	ChatContent string `json:"chatContent"`
}

const (
	Login    = "login"    //登录
	Register = "register" //注册
	Content  = "content"  //聊天内容
)
