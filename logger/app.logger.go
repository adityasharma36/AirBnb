package logger

import (
	"encoding/json"
	

	"go.uber.org/zap"
)


func NewLogger() *zap.Logger{
	
rawJSON := []byte(`{
	"level":"debug",
	"encoding": "json",
	"outputPaths":["stdout","/tmp/logs"],
	"errorOutputPahts" :["stderr"],
	"initialFields": {"foo": "bar"},
	  "encoderConfig": {
	    "messageKey": "message",
	    "levelKey": "level",
	    "levelEncoder": "lowercase"
	  }
}`)

var cfg zap.Config

if err := json.Unmarshal(rawJSON,&cfg); err != nil{
	 panic(err)
}

	logger := zap.Must(cfg.Build());
	

	return logger;
}