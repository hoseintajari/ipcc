package errors

import (
	"company/ipcc/aecbase/translate"
	"errors"
	"fmt"
	"runtime"
	"strings"
)

type Error struct {
	err    error
	stack  string
	params []translate.Arg
}

var (
	Validation                  = ("2|validation error")
	NotFound                    = ("3|not found error")      //nolint
	UploadFailed                = ("4|upload failed")        //nolint
	DuplicateEntity             = ("5|duplicate entity")     //nolint
	ForbiddenEntity             = ("7|forbidden entity")     //nolint
	Unprocessable               = ("8|unprocessable entity") //nolint
	CacheMis                    = ("9|key not found")        //nolint
	SaveData                    = ("10|unable to save")      //nolint
	UpdateData                  = ("11|unable to update")    //nolint
	DeleteData                  = ("12|unable to delete")    //nolint
	RequiredValue               = ("14|required value")      //nolint
	UnableLogin                 = ("15|unable to login")     //nolint
	Unauthorized                = ("16|unauthorized")        //nolint
	WrongRefreshToken           = ("17|wrong refresh token") //nolint
	PermissionRequired          = ("permission is required")
	PermissionActionRequired    = ("permission action is required")
	DuplicateRoleName           = ("duplicate role name")
	RoleNotFound                = ("role not found")
	RoleNotExist                = ("role not exist")
	WrongEmail                  = ("email is wrong")
	WrongMobileNumber           = ("mobile number is wrong")
	DuplicateEmailOrMobile      = ("duplicate email or mobile")
	ExtensionDuplicate          = ("extension is duplicate")
	QueueExtensionDuplicate     = ("queue extension is duplicate")
	IVRExtensionDuplicate       = ("ivr extension is duplicate")
	WrongUserPass               = ("user or password is wrong")
	NotFoundRefreshToken        = ("refresh token not found")
	UserNotLogin                = ("user not logged in")
	AgentExist                  = ("agent already exists")
	NoDataFound                 = ("No data found")
	StartEndTimeRelation        = ("start work time must be less than end work time")
	StartTimeFuture             = ("start time must be in the future")
	JobIsDone                   = ("job is done")
	InvalidInput                = ("invalid input value")
	DuplicateCallback           = ("duplicate callback")
	DuplicateSLA                = ("duplicate SLA")
	QueueRequired               = ("queue is required")
	MissingRequiredParameters   = ("extension, spyExtension, uuid and option are required")
	WrongOptionID               = ("option id is wrong")
	PasswordRequired            = ("password is required")
	ExtensionOutOfRange         = ("extension must be between 1000 and 9999")
	TimeoutMinimumViolation     = ("timeout must be greater than 5 seconds")
	MissingExtensionOrUUID      = ("Extension or UUID is required")
	QueueOutOfRange             = ("Queue extension must be between 500 and 1000")
	IvrExtensionOutOfRange      = ("ivr extension must be between 100 and 500")
	IdRequired                  = ("id is required")
	NotAllowedFileExtension     = ("file extension not allowed")
	WrongReportId               = ("report id is wrong")
	RequiredForm                = ("form is required")
	DuplicateFlow               = ("duplicate flow")
	UniqueCodeRequired          = ("unique code is required")
	TicketRequired              = ("ticket is required")
	IssueTypeRequired           = ("issue type id is required")
	SubjectNotFound             = ("subject not found")
	SubjectRequired             = ("subject is required")
	KeyRequired                 = ("key is required")
	InputRequired               = ("input is required")
	AssigneeRequired            = ("assignee name is required")
	TransitionEndpointsRequired = ("transition from and transition to is required")
	UserHasOpenHistory          = ("user has open history")
	DuplicateCallForward        = ("duplicateCallForward")
	NoFreeAgentInQueue          = ("there is no free agent in Queue")
	CallNotFound                = ("call not found")
	DuplicateReason             = ("duplicate reason")
	DuplicateAgentGroup         = ("duplicate agent_group")
	UserAlreadyLogin            = ("user already login")
	UserHasNoLoggedInQueue      = ("user has no logged in queue")
)

func New(text string, params ...translate.Arg) *Error {
	if text == "" {
		return nil
	}
	stackSize := 1 << 10
	stack := make([]byte, stackSize)
	length := runtime.Stack(stack, false)
	return &Error{
		err:    errors.New(text),
		stack:  string(stack[:length]),
		params: params,
	}
}

func (e Error) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return ""
}

func (e *Error) Msg() string {
	if e != nil && e.err != nil {
		return fmt.Sprintf("%s: %s", e.Stack(), e.err.Error())
	}
	return ""
}

func Is(err, target error) bool {
	var errMsg, targetMsg string

	if err != nil {
		errMsg = err.Error()
	}

	if target != nil {
		targetMsg = target.Error()
	}

	return strings.Contains(errMsg, targetMsg)
}

func As(err error, target any) bool {
	return errors.As(err, target)
}

func (e *Error) Stack() string {
	return e.stack
}

func (e *Error) Params() []translate.Arg {
	return e.params
}

func (e *Error) Wrap(err error) *Error {
	return &Error{err: err, stack: e.stack, params: e.params}
}

func Join(errs ...error) *Error {
	return &Error{err: errors.Join(errs...)}
}

func Unwrap(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return &Error{err: errors.Unwrap(e.err), stack: e.stack, params: e.params}
	}
	return errors.Unwrap(err)
}

func NewByError(err error, params ...translate.Arg) *Error {
	if err == nil {
		return nil
	}
	stackSize := 1 << 10
	stack := make([]byte, stackSize)
	length := runtime.Stack(stack, true)

	return &Error{
		err:    err,
		stack:  string(stack[:length]),
		params: params,
	}
}

func NewErrorf(format string, params ...interface{}) *Error {
	stackSize := 1 << 10
	stack := make([]byte, stackSize)
	length := runtime.Stack(stack, true)

	return &Error{
		err:    fmt.Errorf(format, params...),
		stack:  string(stack[:length]),
		params: nil,
	}
}
