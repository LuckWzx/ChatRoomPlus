package sqlCommand

const (
	SelectUser string = "SELECT user_id,username,password FROM user_info WHERE username = ?"
	InsertUser string = "insert into user_info (username, password) values (?,?)"
	UpdateUser string = "SELECT user_id, username, email FROM user_info WHERE user_id = ?"
	DeleteUser string = "delete from user_info where user_id=?"
)
