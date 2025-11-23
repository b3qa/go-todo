package services

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"todo-api/constants"
	"todo-api/db"
	"todo-api/dto"
	"todo-api/ent/user"
	"todo-api/pkg"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct{}

// TokenDetails ...
type TokenDetails struct {
	AccessToken  string
	RefreshToken string
	AccessUUID   string
	RefreshUUID  string
	AtExpires    int64
	RtExpires    int64
}

type AccessDetails struct {
	AccessUUID string
	UserID     int
}

func EncryptPassword(password string) (string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(passwordHash), nil
}

func ValidatePassword(pwhash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(pwhash), []byte(password))
}

func (s AuthService) Register(request dto.AuthRequest) error {
	ctx, cancel := GetContext()
	defer cancel()

	uid, err := db.GetDB().
		User.Query().
		Where(user.Email(request.Email)).
		OnlyID(ctx)
	if err == nil && uid != 0 {
		return pkg.FormatError(constants.Unauthorized, "Email already exists")
	}

	pwhash, err := EncryptPassword(request.Password)
	if err != nil {
		return err
	}

	err = db.GetDB().User.Create().
		SetEmail(request.Email).
		SetPassword(pwhash).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s AuthService) Login(request dto.AuthRequest) (dto.AuthResponse, error) {
	var rs = dto.AuthResponse{}

	ctx, cancel := GetContext()
	defer cancel()

	u, err := db.GetDB().User.Query().Where(user.Email(request.Email)).Only(ctx)

	if err != nil {
		return rs, pkg.FormatError(constants.Unauthorized, "Invalid username or password")
	}

	if err := ValidatePassword(u.Password, request.Password); err != nil {
		return rs, pkg.FormatError(constants.Unauthorized, "Invalid username or password")
	}

	dt, err := s.CreateToken(u.ID)
	if err != nil {
		return rs, err
	}

	rs.AccessToken = dt.AccessToken
	rs.RefreshToken = dt.RefreshToken

	return rs, nil
}

func (s AuthService) CreateToken(userID int) (*TokenDetails, error) {
	tokenExpiresAtMinutes, _ := strconv.Atoi(os.Getenv("TOKEN_EXPIRES_AT_MINUTES"))
	refreshExpiresAtDays, _ := strconv.Atoi(os.Getenv("REFRESH_EXPIRES_AT_DAYS"))

	details := &TokenDetails{}

	details.AtExpires = time.Now().Add(time.Minute * time.Duration(tokenExpiresAtMinutes)).Unix()
	details.AccessUUID = uuid.New().String()

	details.RtExpires = time.Now().Add(time.Hour * 24 * time.Duration(refreshExpiresAtDays)).Unix()
	details.RefreshUUID = uuid.NewString()

	var err error

	atClaims := jwt.MapClaims{}
	atClaims["authorized"] = true
	atClaims["access_uuid"] = details.AccessUUID
	atClaims["user_id"] = userID
	atClaims["exp"] = details.AtExpires

	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	details.AccessToken, err = at.SignedString([]byte(os.Getenv("ACCESS_SECRET")))
	if err != nil {
		return nil, pkg.FormatError(constants.Unauthorized, "Couldn't create access token")
	}

	rtClaims := jwt.MapClaims{}
	rtClaims["authorized"] = true
	rtClaims["access_uuid"] = details.RefreshUUID
	rtClaims["user_id"] = userID
	rtClaims["exp"] = details.RtExpires

	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)
	details.RefreshToken, err = rt.SignedString([]byte(os.Getenv("REFRESH_SECRET")))
	if err != nil {
		return nil, pkg.FormatError(constants.Unauthorized, "Couldn't create refresh token")
	}

	return details, nil
}

func (s AuthService) ExtractToken(req *http.Request) string {
	bearToken := req.Header.Get("Authorization")
	strArr := strings.Split(bearToken, " ")
	if len(strArr) == 2 {
		return strArr[1]
	}

	return ""
}

func (s AuthService) VerifyToken(req *http.Request) (*jwt.Token, error) {
	tokenStr := s.ExtractToken(req)
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, pkg.FormatError(constants.Unauthorized,
				fmt.Sprintf("Unexpected signing method %v", t.Header["alg"]))
		}

		return []byte(os.Getenv("ACCESS_SECRET")), nil
	})
	if err != nil {
		return nil, err
	}

	return token, nil
}

func (s AuthService) ValidateToken(req *http.Request) error {
	token, err := s.VerifyToken(req)
	if err != nil {
		return err
	}

	if !token.Valid {
		return pkg.FormatError(constants.Unauthorized, "Invalid token")
	}

	return nil
}

func (s AuthService) ExtractTokenMetadata(req *http.Request) (*AccessDetails, error) {
	token, err := s.VerifyToken(req)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		accessUUID, ok := claims["access_uuid"].(string)
		if !ok {
			return nil, fmt.Errorf("auth service: error parsing access_uuid")
		}

		userID, err := strconv.Atoi(fmt.Sprintf("%.f", claims["user_id"]))
		if err != nil {
			return nil, err
		}

		return &AccessDetails{
			AccessUUID: accessUUID,
			UserID:     userID,
		}, nil
	}

	return nil, fmt.Errorf("auth service: Invalid token")
}

func (s AuthService) GetCurrentUserID(req *http.Request) (int, error) {
	dt, err := s.ExtractTokenMetadata(req)
	if err != nil {
		return 0, err
	}

	return dt.UserID, nil
}
