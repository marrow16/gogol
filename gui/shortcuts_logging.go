package gui

import (
	"github.com/marrow16/gogol/gui/shortcuts"
	"io"
	"log/slog"
	"os"
	"strings"
)

func (c *Core) shortcutLog(msgf string, repeats []int) {
	if (strings.HasPrefix(msgf, `"`) && strings.HasSuffix(msgf, `"`)) || (strings.HasPrefix(msgf, `'`) && strings.HasSuffix(msgf, `'`)) {
		msgf = msgf[1 : len(msgf)-1]
	}
	msg := c.shortcutFormat(msgf, repeats) + "\n"
	_, _ = c.shortcutLogger.Write([]byte(msg))
}

func (c *Core) setupShortcutLogger() {
	if fp, err := resolveSavePath("./output.log"); err == nil {
		c.shortcutLogger = &shortcutsLogger{
			filename: fp,
		}
	}
}

func (c *Core) setupShortcutErrorLogger() {
	if fp, err := resolveSavePath("./errors.log"); err == nil {
		el := &shortcutsLogger{
			filename: fp,
		}
		w := io.Writer(el)
		el.logger = slog.New(slog.NewJSONHandler(w, nil))
		c.shortcutErrorLogger = el
	}
}

type shortcutsLogger struct {
	filename string
	logger   *slog.Logger
}

func (l *shortcutsLogger) Write(p []byte) (n int, err error) {
	if l != nil {
		if f, fErr := os.OpenFile(l.filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); fErr == nil {
			defer func() {
				_ = f.Close()
			}()
			return f.Write(p)
		}
	}
	return n, err
}

func (l *shortcutsLogger) Error(err error, callStack []string, ah *shortcuts.ActionHolder, addArgs ...any) {
	if err != nil && l != nil && l.logger != nil {
		args := make([]any, 0)
		if len(callStack) > 0 {
			args = append(args, "shortcut", callStack[len(callStack)-1])
			if len(callStack) > 1 {
				args = append(args, "call-stack", strings.Join(callStack, " "))
			}
		}
		args = append(args, addArgs...)
		if ah != nil {
			action := ah.Action.String()
			if ah.IsInc {
				action += "++"
			}
			if ah.IsDec {
				action += "--"
			}
			args = append(args, "action", action)
			if ah.HasOperand {
				args = append(args, "operand", ah.Operand)
			}
		}
		l.logger.Error(err.Error(), args...)
	}
}

func (l *shortcutsLogger) Warn(msg string, callStack []string, ah *shortcuts.ActionHolder, args ...any) {
	if l != nil && l.logger != nil {
		if len(callStack) > 0 {
			args = append(args, "shortcut", callStack[len(callStack)-1])
			if len(callStack) > 1 {
				args = append(args, "call-stack", strings.Join(callStack, " "))
			}
		}
		if ah != nil {
			action := ah.Action.String()
			if ah.IsInc {
				action += "++"
			}
			if ah.IsDec {
				action += "--"
			}
			args = append(args, "action", action)
			if ah.HasOperand {
				args = append(args, "operand", ah.Operand)
			}
		}
		l.logger.Warn(msg, args...)
	}
}
