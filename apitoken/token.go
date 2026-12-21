package apitoken

var defaultJsonCoder = NewUnencryptedCoder(DefaultEncoding)

func DecodeToken(encodedToken string, target any) (isEmpty bool, err error) {
	return defaultJsonCoder.DecodeToken(encodedToken, target)
}

func EncodeToken(target any) string {
	return defaultJsonCoder.EncodeToken(target)
}
