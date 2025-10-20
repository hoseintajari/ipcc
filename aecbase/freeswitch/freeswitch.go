package freeswitch

import (
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/log"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/percipia/eslgo"
	"github.com/percipia/eslgo/command"
)

type callCenterConnection struct {
	conn *eslgo.Conn
}

var (
	callCenterConn *callCenterConnection
)

// Config : call center config
type Config struct {
	Scheduler       bool
	IsDisableLogger bool
	Host            string
	Port            string
	Password        string
	HandleFSFunc    func(e *eslgo.Event)
}

// GetConnection : get call center connection
func GetConnection() *callCenterConnection {
	return callCenterConn
}

// InitCallCenterConn init callcenter connections
func InitCallCenterConn(cnf *Config) error {

	if cnf.IsDisableLogger {
		eslgo.DefaultInboundOptions.Logger = eslgo.NilLogger{}
	}
	conn, err := eslgo.Dial(cnf.Host+":"+cnf.Port, cnf.Password, func() {
		if !cnf.IsDisableLogger {
			ctx := log.NewContextWithValue(context.Background(), "", "disconnect from callcenter", "", 500, "", "", log.GetTypeValueDomain(), "", "", "", "", time.Now())
			log.Error(ctx, fmt.Sprintf("disconnect from callcenter "))
		}

	})

	if err != nil {
		return err
	}
	callCenterConn = &callCenterConnection{conn: conn}

	go reconnect(cnf)

	if cnf.Scheduler {
		go callCenterConn.conn.RegisterEventListener(eslgo.EventListenAll, cnf.HandleFSFunc)

		callCenterConn.conn.EnableEvents(context.Background())
	}

	return nil
}

func reconnect(cnf *Config) {
	for {
		time.Sleep(5 * time.Second)
		if err := callCenterConn.Ping(); err != nil {
			ctx := log.NewContextWithValue(context.Background(), "", "reconnect to call center", "", 500, "", "", log.GetTypeValueDomain(), "", "", "", "", time.Now())
			log.Error(ctx, fmt.Sprintf("reconnect to call center : "+err.Error()))
			if err := InitCallCenterConn(cnf); err == nil {
				return
			}
		}
	}
}

// Ping :
func (conn *callCenterConnection) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp, err := conn.conn.SendCommand(ctx, command.API{Command: "status"})
	if err != nil {
		return err
	}

	if strings.Contains(string(resp.Body), "FreeSWITCH") && strings.Contains(string(resp.Body), "(Version") {
		return nil
	}

	return errors.NewErrorf("error in ping callcenter : %s", string(resp.Body))
}

func (conn *callCenterConnection) SendCommand(ctx context.Context, command command.Command) (*eslgo.RawResponse, error) {
	return conn.conn.SendCommand(ctx, command)
}

// FormatPhoneNumber : format phone number
func FormatPhoneNumber(phoneNumber string) string {
	if !strings.HasPrefix(phoneNumber, "98") && !strings.HasPrefix(phoneNumber, "0") {
		phoneNumber = "0" + phoneNumber
	}
	return phoneNumber
}
