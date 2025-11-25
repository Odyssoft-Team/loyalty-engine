package points

func GetUserBalance(userID string) Balance {
	return Balance{
		UserID: userID,
		Points: 0,
	}
}
