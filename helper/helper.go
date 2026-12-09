package helper

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unsafe"
	"uuid"

	"github.com/goccy/go-json/v2"
	"github.com/godruoyi/go-snowflake"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/roysitumorang/laukpauk/keys"
	"github.com/roysitumorang/laukpauk/pools"
	"github.com/sqids/sqids-go"
)

const (
	numbers             = "0123456789"
	base58alphabets     = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	lowerCasedAlphabets = "123456789abcdefghijkmnopqrstuvwxyz"
)

var (
	env,
	jwtIssuer string
	kafkaBrokers           []string
	loginMaxFailedAttempts int
	loginLockoutDuration,
	passwordResetTokenAge,
	passwordResetResendInterval,
	loginOtpTokenAge,
	loginOtpResendInterval,
	accessTokenAge time.Duration
	shortUniqueIDs      *sqids.Sqids
	privateKey          *rsa.PrivateKey
	encryptionSecretKey []byte
	InitHelper          = sync.OnceValue(func() (err error) {
		if err = godotenv.Load(".env"); err != nil {
			return err
		}
		location, ok := os.LookupEnv("TZ")
		if !ok || location == "" {
			return errors.New("env TZ is required")
		}
		timezone, err := time.LoadLocation(location)
		if err != nil {
			return
		}
		time.Local = timezone
		if env, ok = os.LookupEnv("ENV"); !ok {
			return errors.New("env ENV is required")
		}
		if env == "" {
			env = "development"
		}
		if jwtIssuer, ok = os.LookupEnv("JWT_ISSUER"); !ok || jwtIssuer == "" {
			return errors.New("env JWT_ISSUER is required")
		}
		envKafkaBrokers, ok := os.LookupEnv("KAFKA_BROKERS")
		if !ok || envKafkaBrokers == "" {
			return errors.New("env KAFKA_BROKERS is required")
		}
		kafkaBrokers = strings.Split(envKafkaBrokers, ";")
		envLoginMaxFailedAttempts, ok := os.LookupEnv("LOGIN_MAX_FAILED_ATTEMPTS")
		if !ok || envLoginMaxFailedAttempts == "" {
			return errors.New("env LOGIN_MAX_FAILED_ATTEMPTS is required")
		}
		if loginMaxFailedAttempts, err = strconv.Atoi(envLoginMaxFailedAttempts); err != nil || loginMaxFailedAttempts < 1 {
			return errors.New("env LOGIN_MAX_FAILED_ATTEMPS requires a positive integer")
		}
		envLoginLockoutDuration, ok := os.LookupEnv("LOGIN_LOCKOUT_DURATION")
		if !ok || envLoginLockoutDuration == "" {
			return errors.New("env LOGIN_LOCKOUT_DURATION is required")
		}
		if loginLockoutDuration, err = time.ParseDuration(envLoginLockoutDuration); err != nil {
			return
		}
		envPasswordResetTokenAge, ok := os.LookupEnv("PASSWORD_RESET_TOKEN_AGE")
		if !ok || envPasswordResetTokenAge == "" {
			return errors.New("env PASSWORD_RESET_TOKEN_AGE is required")
		}
		if passwordResetTokenAge, err = time.ParseDuration(envPasswordResetTokenAge); err != nil || passwordResetTokenAge <= 0 {
			return errors.New("env PASSWORD_RESET_TOKEN_AGE requires a positive duration")
		}
		envPasswordResetResendInterval, ok := os.LookupEnv("PASSWORD_RESET_RESEND_INTERVAL")
		if !ok || envPasswordResetResendInterval == "" {
			return errors.New("env PASSWORD_RESET_RESEND_INTERVAL is required")
		}
		if passwordResetResendInterval, err = time.ParseDuration(envPasswordResetResendInterval); err != nil || passwordResetResendInterval < 0 {
			return errors.New("env PASSWORD_RESET_RESEND_INTERVAL requires a duration, min. 0")
		}
		envLoginOtpTokenAge, ok := os.LookupEnv("LOGIN_OTP_TOKEN_AGE")
		if !ok || envLoginOtpTokenAge == "" {
			return errors.New("env LOGIN_OTP_TOKEN_AGE is required")
		}
		if loginOtpTokenAge, err = time.ParseDuration(envLoginOtpTokenAge); err != nil || loginOtpTokenAge <= 0 {
			return errors.New("env LOGIN_OTP_TOKEN_AGE requires a positive duration")
		}
		envLoginOtpResendInterval, ok := os.LookupEnv("LOGIN_OTP_RESEND_INTERVAL")
		if !ok || envLoginOtpResendInterval == "" {
			return errors.New("env LOGIN_OTP_RESEND_INTERVAL is required")
		}
		if loginOtpResendInterval, err = time.ParseDuration(envLoginOtpResendInterval); err != nil || loginOtpResendInterval < 0 {
			return errors.New("env LOGIN_OTP_RESEND_INTERVAL requires a duration, min. 0")
		}
		envSqidsMinLength, ok := os.LookupEnv("SQIDS_MIN_LENGTH")
		if !ok || envSqidsMinLength == "" {
			return errors.New("env SQIDS_MIN_LENGTH is required")
		}
		sqidsMinLength, err := strconv.ParseUint(envSqidsMinLength, 10, 8)
		if err != nil || sqidsMinLength < 1 {
			return fmt.Errorf("env SQIDS_MIN_LENGTH requires a positive integer, min. 1, max %d", math.MaxUint8)
		}
		if shortUniqueIDs, err = sqids.New(sqids.Options{
			Alphabet:  lowerCasedAlphabets,
			MinLength: uint8(sqidsMinLength),
		}); err != nil {
			return
		}
		envAccesTokenAge, ok := os.LookupEnv("ACCESS_TOKEN_AGE")
		if !ok || envAccesTokenAge == "" {
			return errors.New("env ACCESS_TOKEN_AGE is required")
		}
		if accessTokenAge, err = time.ParseDuration(envAccesTokenAge); err != nil {
			return
		}
		if privateKey, err = keys.InitPrivateKey(); err != nil {
			return
		}
		envEncryptionSecretKey, ok := os.LookupEnv("ENCRYPTION_SECRET_KEY")
		if !ok || envEncryptionSecretKey == "" {
			return errors.New("env ENCRYPTION_SECRET_KEY is required")
		}
		if n := len(envEncryptionSecretKey); n != 16 && n != 24 && n != 32 {
			return errors.New("env ENCRYPTION_SECRET_KEY must be 16, 24 or 32 bytes (an AES key)")
		}
		encryptionSecretKey = String2ByteSlice(envEncryptionSecretKey)
		return
	})
)

func String2ByteSlice(str string) []byte {
	return unsafe.Slice(unsafe.StringData(str), len(str))
}

func ByteSlice2String(bs []byte) string {
	return *(*string)(unsafe.Pointer(&bs))
}

func GenerateSnowflakeID() uint64 {
	return snowflake.ID()
}

func EncodeShortUniqueIDs(numbers ...uint64) (string, error) {
	n := len(numbers)
	if n == 0 {
		return "", nil
	}
	return shortUniqueIDs.Encode(numbers)
}

func DecodeShortUniqueIDs(id string) uint64 {
	if id == "" {
		return 0
	}
	unsignedNumbers := shortUniqueIDs.Decode(id)
	if len(unsignedNumbers) == 0 {
		return 0
	}
	return unsignedNumbers[0]
}

func GenerateUniqueID() string {
	return uuid.New().String()
}

func GetEnv() string {
	return env
}

func Transcode(input, output any) error {
	buffer, err := json.Marshal(input)
	if err != nil {
		return err
	}
	return json.Unmarshal(buffer, output)
}

func GetJwtIssuer() string {
	return jwtIssuer
}

func GenerateAccessToken(id, subject, audience string, createdAt, expiredAt time.Time) (string, error) {
	numericDate := jwt.NewNumericDate(createdAt)
	var claims jwt.RegisteredClaims
	claims.ID = id
	claims.Subject = subject
	claims.Audience = append(claims.Audience, audience)
	claims.Issuer = jwtIssuer
	claims.IssuedAt = numericDate
	claims.NotBefore = numericDate
	claims.ExpiresAt = jwt.NewNumericDate(expiredAt)
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

func GetKafkaBrokers() []string {
	return kafkaBrokers
}

// RandomString generate random string
func RandomString(length int) string {
	randomBytes := make([]byte, length)
	for {
		if _, err := rand.Read(randomBytes); err == nil {
			break
		}
	}
	for i := range length {
		randomBytes[i] = base58alphabets[randomBytes[i]%58]
	}
	return ByteSlice2String(randomBytes)
}

// RandomNumber generate random number
func RandomNumber(length int) string {
	randomBytes := make([]byte, length)
	for {
		if _, err := rand.Read(randomBytes); err == nil {
			break
		}
	}
	for i := range length {
		randomBytes[i] = numbers[randomBytes[i]%10]
	}
	return ByteSlice2String(randomBytes)
}

func ValidPassword(password string) bool {
	var hasUpperCase,
		hasLowerCase,
		hasNumber,
		hasSymbol bool
	length := len(password)
	for _, char := range password {
		hasUpperCase = hasUpperCase || unicode.IsUpper(char)
		hasLowerCase = hasLowerCase || unicode.IsLower(char)
		hasNumber = hasNumber || unicode.IsNumber(char)
		hasSymbol = hasSymbol || unicode.IsPunct(char) || unicode.IsSymbol(char)
	}
	return hasUpperCase &&
		hasLowerCase &&
		hasNumber &&
		hasSymbol &&
		length >= 8
}

func Base64Decode(input string) (string, error) {
	output, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		if _, ok := err.(base64.CorruptInputError); ok {
			err = errors.New("malformed input")
		}
		return "", err
	}
	return ByteSlice2String(output), nil
}

func GetLoginMaxFailedAttempts() int {
	return loginMaxFailedAttempts
}

func GetLoginLockoutDuration() time.Duration {
	return loginLockoutDuration
}

func GetPasswordResetTokenAge() time.Duration {
	return passwordResetTokenAge
}

func GetPasswordResetResendInterval() time.Duration {
	return passwordResetResendInterval
}

func GetLoginOtpTokenAge() time.Duration {
	return loginOtpTokenAge
}

func GetLoginOtpResendInterval() time.Duration {
	return loginOtpResendInterval
}

func GetAccessTokenAge() time.Duration {
	return accessTokenAge
}

func Sprintf(format string, a ...any) string {
	sb := pools.BuilderPool.Get()
	defer func() {
		sb.Reset()
		pools.BuilderPool.Put(sb)
	}()
	_, _ = fmt.Fprintf(sb, format, a...)
	return sb.String()
}

func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	if maxLength <= 0 {
		return ""
	}
	return unsafe.String(unsafe.StringData(s), maxLength)
}

func PhotoDirectory() string {
	return os.Getenv("PHOTO_DIRECTORY")
}

func PhotoPath(filename string, baseURLs ...string) string {
	var baseURL string
	if len(baseURLs) > 0 {
		baseURL = baseURLs[0]
	}
	return Sprintf("%s/%s/%s", baseURL, PhotoDirectory(), filename)
}

func PhotoLocation(filename string) string {
	return Sprintf(".%s", PhotoPath(filename))
}

func RandomInteger(bound int64) int64 {
	max := big.NewInt(bound)
	var (
		n   *big.Int
		err error
	)
	for {
		if n, err = rand.Int(rand.Reader, max); err == nil {
			break
		}
	}
	return n.Int64()
}

func ValidLatitude(latitude float64) bool {
	return latitude >= -90 && latitude <= 90
}

func ValidLongitude(longitude float64) bool {
	return longitude >= -180 && longitude <= 180
}

func Encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(encryptionSecretKey)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aesGCM.Seal(nonce, nonce, String2ByteSlice(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func Decrypt(cryptoText string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(encryptionSecretKey)
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", errors.New("ciphertext too short")
	}
	nonce, actualCiphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := aesGCM.Open(nil, nonce, actualCiphertext, nil)
	if err != nil {
		return "", err
	}
	return ByteSlice2String(plaintext), nil
}

func GetEncryptionSecretKey() []byte {
	return encryptionSecretKey
}
