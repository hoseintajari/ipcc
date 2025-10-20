package validator

import (
	"company/ipcc/aecbase/errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var validate *validator.Validate

const (
	AlphaNumeric = "alphanum"
	Alpha        = "alpha"
	Numeric      = "numeric"
	IP           = "ip"
	Boolean      = "boolean"
	IsColor      = "iscolor"
	Email        = "email"
	ValidStr     = "validstr"
	EqField      = "eqfield"
	Required     = "required"
	NationalID   = "nationalid"
)

func init() {
	validate = validator.New()
	validate.RegisterValidation("validstr", validStr)
	validate.RegisterValidation("nationalid", validateNationalID)
}

func validStr(fl validator.FieldLevel) bool {
	return validate.Var(fl.Field().String(), "excludesall=^<>'\";&*%=") == nil
}

func ValidateStruct(st interface{}) error {
	if err := (validate.Struct(st)); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func ValidateVar(field interface{}, tag string) error {
	if err := (validate.Var(field, tag)); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func VarWithValue(field interface{}, other interface{}, tag string) error {
	if err := (validate.VarWithValue(field, other, tag)); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// ValidateWhitelistedHTML
// wl sample  = ["p","h1","h2"]
func ValidateWhitelistedHTML(in string, wl []string) error {
	for {
		indexStart := strings.Index(in, "<")
		indexEnd := strings.Index(in, ">")
		flag := false
		if indexStart >= 0 && indexEnd >= 0 {
			tag := in[indexStart+1 : indexEnd]
			tag = strings.Trim(tag, "/")
			for _, v := range wl {
				if len(v) > len(tag) {
					continue
				}
				if v == tag[:len(v)] {
					flag = true
					break
				}
			}
			if !flag {
				return errors.NewByError(errors.New("forbidden html used , " + tag))
			}

		} else {
			break
		}
		in = in[:indexStart] + in[indexEnd+1:]
	}
	return nil
}

func validateNationalID(fl validator.FieldLevel) bool {
	var (
		sum, specNum int
	)

	id, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	length := len(id)
	if length > 10 || length < 8 {
		return false
	}
	requiredZero := 10 - length
	for i := 0; i < requiredZero; i++ {
		id = "0" + id
	}
	length = len(id)

	for i, n := range id {
		num, err := strconv.Atoi(string(n))
		if err != nil {
			return false
		}

		if i == length-1 {
			specNum = num
			continue
		}

		sum += num * (length - i)

	}

	r := sum % 11

	if (r < 2 && specNum == r) || (r >= 2 && specNum == (11-r)) {
		return true
	}

	return false
}

// ValidateEmail validate email
func ValidateEmail(email string) bool {
	Re := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	return Re.MatchString(email)
}

// ValidateMobile validate mobile number
func ValidateMobile(mobile string) bool {
	Re := regexp.MustCompile(`^09[0-9]{9}$`)
	return Re.MatchString(mobile)
}

// ValidatePrimitiveID : validate primitive id
func ValidatePrimitiveID(idstr string) (primitive.ObjectID, error) {
	id, err := primitive.ObjectIDFromHex(idstr)
	if err != nil {
		return id, errors.NewByError(err)
	}
	return id, nil
}

// ValidateInt : validate int
func ValidateInt(str string, isRequired bool) (int, error) {

	id, err := strconv.Atoi(str)
	if isRequired && err != nil {
		return 0, errors.New(errors.InvalidInput)
	}
	return id, nil
}

// Validate : validate string
func Validate(str string) error {
	if strings.TrimSpace(str) == "" {
		return errors.New(errors.InvalidInput)
	}
	return nil
}
