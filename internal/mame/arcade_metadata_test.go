package mame

import (
	"encoding/xml"
	"testing"
)

func TestArcadeTechnicalMetadata(t *testing.T) {
	var mx machineXML
	err := xml.Unmarshal([]byte(`<machine><display rotate="270" width="320" height="240" refresh="60.123" type="raster"/><input players="2"><control type="joy" player="1" buttons="3" ways="8"/><control type="joy" player="2" buttons="3" ways="8"/></input><driver status="good"/></machine>`), &mx)
	if err != nil {
		t.Fatal(err)
	}
	o, v, c := arcadeTechnicalMetadata(mx)
	if o != "V" || v != "320×240 · 60.12 Hz" || c != "8-way joystick · 3 buttons" || mx.Input.Players != 2 || mx.Driver.Status != "good" {
		t.Fatalf("unexpected metadata: %q %q %q %+v", o, v, c, mx.Input)
	}
	o, v, c = arcadeTechnicalMetadata(machineXML{})
	if o != "" || v != "" || c != "" {
		t.Fatal("missing metadata must remain unknown")
	}
}
