package indicators_test

import (
	"testing"
	"time"

	"github.com/thetruetrade/gotrade"
	"github.com/thetruetrade/gotrade/indicators"
)

func TestAdlZeroRange(t *testing.T) {
	adl, err := indicators.NewAdl()
	if err != nil {
		t.Fatal(err)
	}
	for i, tick := range []gotrade.DOHLCV{
		gotrade.NewDOHLCVDataItem(time.Time{}, 9, 10, 8, 10, 5),
		gotrade.NewDOHLCVDataItem(time.Time{}, 10, 10, 10, 10, 20),
		gotrade.NewDOHLCVDataItem(time.Time{}, 10, 11, 9, 9, 2),
	} {
		adl.ReceiveDOHLCVTick(tick, i+1)
	}
	if len(adl.Data) != 3 || adl.Data[0] != 5 || adl.Data[1] != 5 || adl.Data[2] != 3 {
		t.Fatalf("got %v, want [5 5 3]", adl.Data)
	}
}
