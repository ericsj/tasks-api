package domain

type User struct {
	Id int 
	Email string
	PasswordHash string
}

type FilteredUserAttributes struct {
	Id int 
	Email string
}

type RegisterInput struct {
	Email string
	Password string
}

type LoginInput struct {
	Email string
	Password string
}

type LoginOutput struct {
	Token string
	User FilteredUserAttributes
}