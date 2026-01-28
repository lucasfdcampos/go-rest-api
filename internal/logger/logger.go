package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

// Init inicializa o logger estruturado
func Init(mode string) {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)

	// Configurar formato baseado no modo
	if mode == "release" {
		Log.SetFormatter(&logrus.JSONFormatter{})
		Log.SetLevel(logrus.InfoLevel)
	} else {
		Log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
			ForceColors:   true,
		})
		Log.SetLevel(logrus.DebugLevel)
	}
}

// Info loga mensagem de informação
func Info(msg string, fields logrus.Fields) {
	if fields == nil {
		Log.Info(msg)
		return
	}
	Log.WithFields(fields).Info(msg)
}

// Error loga mensagem de erro
func Error(msg string, err error, fields logrus.Fields) {
	if fields == nil {
		fields = logrus.Fields{}
	}
	fields["error"] = err.Error()
	Log.WithFields(fields).Error(msg)
}

// Debug loga mensagem de debug
func Debug(msg string, fields logrus.Fields) {
	if fields == nil {
		Log.Debug(msg)
		return
	}
	Log.WithFields(fields).Debug(msg)
}

// Warn loga mensagem de aviso
func Warn(msg string, fields logrus.Fields) {
	if fields == nil {
		Log.Warn(msg)
		return
	}
	Log.WithFields(fields).Warn(msg)
}
