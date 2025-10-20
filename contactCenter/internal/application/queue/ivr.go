package queue

import (
	"company/ipcc/aecbase/web"
	"company/ipcc/contactCenter/internal/domain/queue"
	"context"
	"strings"

	"github.com/labstack/echo/v4"
)

func restOfIVR(i *queue.IVRMenu) echo.Map {
	return map[string]interface{}{
		"id":                     i.ID,
		"ivrMenuName":            i.IVRMenuName,
		"ivrMenuExtension":       i.IVRMenuExtension,
		"ivrMenuGreetLong":       i.IVRMenuGreetLong,
		"ivrMenuGreetLongObj":    restOfRecording(i.IVRMenuGreetLongObject),
		"ivrMenuGreetShort":      i.IVRMenuGreetShort,
		"ivrMenuGreetShortObj":   restOfRecording(i.IVRMenuGreetShortObject),
		"ivrMenuInvalidSound":    i.IVRMenuInvalidSound,
		"ivrMenuInvalidSoundObj": restOfRecording(i.IVRMenuInvalidSoundObject),
		"ivrMenuTimeout":         i.IVRMenuTimeout,
		"ivrMenuDescription":     i.IVRMenuDescription,
		"options":                restOfIVROptions(i.IVRMenuOptions),
	}
}

func restOfIVROptions(o []queue.IVRMenuOption) []echo.Map {
	options := make([]echo.Map, len(o))
	for i, v := range o {
		tmp := strings.Split(v.IVRMenuOptionParam, " ")
		extension := ""
		if len(tmp) > 1 {
			extension = tmp[1]
		}
		options[i] = echo.Map{
			"extension": extension,
			"digit":     v.IVRMenuOptionDigits,
			"type":      v.IVRMenuOptionDescription,
		}
	}
	return options
}

func (f *ivrForm) upsertIVR(ctx context.Context) error {
	ivr := new(queue.IVRMenu)
	ivr.ID = f.ID
	ivr.IVRMenuName = f.IVRMenuName
	ivr.IVRMenuExtension = f.IVRMenuExtension
	ivr.IVRMenuGreetLong = f.IVRMenuGreetLong
	ivr.IVRMenuGreetShort = f.IVRMenuGreetShort
	ivr.IVRMenuInvalidSound = f.IVRMenuInvalidSound
	ivr.IVRMenuTimeout = f.IVRMenuTimeout
	ivr.IVRMenuDescription = f.IVRMenuDescription
	for _, o := range f.Options {
		ivr.IVRMenuOptions = append(ivr.IVRMenuOptions, queue.IVRMenuOption{
			IVRMenuOptionDigits:      o.Digit,
			IVRMenuOptionAction:      "menu-exec-app",
			IVRMenuOptionParam:       "transfer " + o.Extension + " XML ",
			IVRMenuOptionDescription: o.Type,
		})
	}
	return ivr.Upsert(ctx)

}

func ivrList(ctx context.Context, p *web.Pagination, search string) ([]echo.Map, error) {
	ivrs := new(queue.IVRMenus)

	if err := ivrs.List(ctx, p, search); err != nil {
		return nil, err
	}

	ivrList := make([]echo.Map, len(*ivrs))
	for i, v := range *ivrs {
		ivrList[i] = restOfIVR(&v)
	}

	return ivrList, nil
}

func loadIVR(ctx context.Context, id string) (echo.Map, error) {
	ivr := new(queue.IVRMenu)
	ivr.ID = id
	if err := ivr.Load(ctx); err != nil {
		return nil, err
	}
	return restOfIVR(ivr), nil
}

func deleteIVR(ctx context.Context, id string) error {
	return queue.RemoveIVR(ctx, id)
}
