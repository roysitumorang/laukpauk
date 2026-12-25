package helper

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/roysitumorang/laukpauk/keys"
	"github.com/roysitumorang/laukpauk/pools"
)

const (
	numbers         = "0123456789"
	base58alphabets = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

var (
	env,
	jwtIssuer string
	loginMaxFailedAttempts int
	loginLockoutDuration,
	whatsappCodeAge,
	accessTokenAge time.Duration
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
		// the job queue: kafka (the default) or postgres
		switch os.Getenv("JOB_QUEUE_DRIVER") {
		case "", "kafka":
			envKafkaBrokers, ok := os.LookupEnv("KAFKA_BROKERS")
			if !ok || envKafkaBrokers == "" {
				return errors.New("env KAFKA_BROKERS is required")
			}
		case "postgres":
		default:
			return errors.New("env JOB_QUEUE_DRIVER must be kafka or postgres")
		}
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
		envWhatsappCodeAge, ok := os.LookupEnv("WHATSAPP_CODE_AGE")
		if !ok || envWhatsappCodeAge == "" {
			return errors.New("env WHATSAPP_CODE_AGE is required")
		}
		if whatsappCodeAge, err = time.ParseDuration(envWhatsappCodeAge); err != nil || whatsappCodeAge <= 0 {
			return errors.New("env WHATSAPP_CODE_AGE requires a positive duration")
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

func GetEnv() string {
	return env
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

// GetWhatsappCodeAge is how long a code the user sends from the account's WhatsApp stays valid.
func GetWhatsappCodeAge() time.Duration {
	return whatsappCodeAge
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

// PhotoURL is a stored photo's full URL: PHOTO_BASE_URL (else DOMAIN), PHOTO_DIRECTORY, then the filename, e.g.
// https://api.laukpauk.id/images/01a2f3c4-77aa-7b10-9e21-3c4d5e6f7a8b.webp; "" when there is no photo.
func PhotoURL(filename string) string {
	if filename == "" {
		return ""
	}
	baseURL := os.Getenv("PHOTO_BASE_URL")
	if baseURL == "" {
		baseURL = os.Getenv("DOMAIN")
	}
	return PhotoPath(filename, strings.TrimRight(baseURL, "/"))
}

func PhotoLocation(filename string) string {
	return Sprintf(".%s", PhotoPath(filename))
}

func GetEncryptionSecretKey() []byte {
	return encryptionSecretKey
}

// PhotoThumbnailWidth is the width of a photo's small copy, made at upload for lists and tiles.
const PhotoThumbnailWidth = 400

// PhotoThumbnailFilename is the file name of a photo's small copy: 0190...ab.webp -> 0190...ab_thumb.webp. A client
// that can't load it (photos stored before small copies existed) falls back to the photo itself.
func PhotoThumbnailFilename(filename string) string {
	return Sprintf("%s_thumb.webp", strings.TrimSuffix(filename, ".webp"))
}

// Thumbnail scales img down to width pixels wide, keeping its proportions; each new pixel is the average of the
// pixels it covers. An image no wider than width is returned as it is.
func Thumbnail(img image.Image, width int) image.Image {
	bounds := img.Bounds()
	sourceWidth, sourceHeight := bounds.Dx(), bounds.Dy()
	if sourceWidth <= width {
		return img
	}
	height := max(1, sourceHeight*width/sourceWidth)
	response := image.NewRGBA64(image.Rect(0, 0, width, height))
	for y := range height {
		y0, y1 := bounds.Min.Y+y*sourceHeight/height, bounds.Min.Y+(y+1)*sourceHeight/height
		for x := range width {
			x0, x1 := bounds.Min.X+x*sourceWidth/width, bounds.Min.X+(x+1)*sourceWidth/width
			var r, g, b, a, n uint64
			for sy := y0; sy < max(y1, y0+1); sy++ {
				for sx := x0; sx < max(x1, x0+1); sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r, g, b, a, n = r+uint64(cr), g+uint64(cg), b+uint64(cb), a+uint64(ca), n+1
				}
			}
			response.SetRGBA64(x, y, color.RGBA64{R: uint16(r / n), G: uint16(g / n), B: uint16(b / n), A: uint16(a / n)})
		}
	}
	return response
}
