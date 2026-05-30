package repository

// UserRepo define the contract (Interface) to access user's data
type UserRepo interface {
	// List of methods
	GetPublicKeyByUsername(user string) (string, error)
	//GetPublicKeys()
	//UpdateKeys()
	//RegisterNewKey()
}

// userRepoImpl is the db Connnector
type userRepoImpl struct {
	// to complete with the connector
	// db *sql.DB
}

func NewUserRepo() UserRepo {
	return &userRepoImpl{}
}

// For a given username, return from the user's db the associated public key
func (r *userRepoImpl) GetPublicKeyByUsername(user string) (string, error) {
	return "", nil
}
