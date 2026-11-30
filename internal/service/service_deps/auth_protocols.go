package service_deps

type TokenManager interface {
	Issue(UserId int) (string, error) 
	Parse(raw string) (int, error)
}

type CryptoHandler interface {
	CompareHashAndPassword (password, hash string) error
	GenerateHashFromPassword  (password string) (string, error)
}