package model

// 服务端保存和返回的用户数据
type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Age          int    `json:"age"`
	UserName     string `json:"username"` //登录账号，和上面的name不一样，这个值要求唯一（便于查询），上面那个name可以重复
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
}

func (u User) TableName() string {
	return "user"
}
