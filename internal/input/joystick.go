package input

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
)

const (
	jsEventButton = 0x01
	jsEventAxis   = 0x02
	jsEventInit   = 0x80
)

// PadEvent representa uma ação discreta do controle para menus e diálogos.
type PadEvent int

const (
	PadNone PadEvent = iota
	PadUp
	PadDown
	PadLeft
	PadRight
	PadConfirm
	PadBack
)

// Joystick lê eixos analógicos/D-pad e botões de todos os /dev/input/js* no Linux em Go puro.
// Abrir todos os dispositivos evita o problema de teclados analógicos (ex.: Keychron HE) ocuparem js0.
type Joystick struct {
	mu     sync.Mutex
	files  []*os.File
	x      float64
	y      float64
	prevX  int
	prevY  int
	events chan PadEvent
}

// OpenAllJoysticks abre todos os dispositivos /dev/input/js* disponíveis.
func OpenAllJoysticks() *Joystick {
	j := &Joystick{events: make(chan PadEvent, 32)}
	matches, _ := filepath.Glob("/dev/input/js*")
	for _, path := range matches {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		j.files = append(j.files, f)
		go j.readLoop(f)
	}
	return j
}

func (j *Joystick) emit(ev PadEvent) {
	select {
	case j.events <- ev:
	default:
	}
}

func (j *Joystick) readLoop(f *os.File) {
	buf := make([]byte, 8)
	for {
		n, err := f.Read(buf)
		if err != nil || n != 8 {
			return
		}
		val := int16(binary.LittleEndian.Uint16(buf[4:6]))
		rawType := buf[6]
		isInit := rawType&jsEventInit != 0
		evType := rawType &^ jsEventInit
		num := buf[7]

		if evType == jsEventButton {
			if isInit || val != 1 {
				continue
			}
			switch num {
			case 0: // A / Cross
				j.emit(PadConfirm)
			case 1: // B / Circle
				j.emit(PadBack)
			}
			continue
		}

		if evType != jsEventAxis {
			continue
		}
		norm := float64(val) / 32767.0
		if norm > -0.25 && norm < 0.25 {
			norm = 0
		}

		j.mu.Lock()
		switch num {
		case 0, 6: // Analógico esquerdo X / D-pad X
			j.x = norm
			dir := 0
			if norm < -0.5 {
				dir = -1
			} else if norm > 0.5 {
				dir = 1
			}
			if !isInit && dir != j.prevX {
				if dir == -1 {
					j.emit(PadLeft)
				} else if dir == 1 {
					j.emit(PadRight)
				}
			}
			j.prevX = dir
		case 1, 7: // Analógico esquerdo Y / D-pad Y
			j.y = norm
			dir := 0
			if norm < -0.5 {
				dir = -1
			} else if norm > 0.5 {
				dir = 1
			}
			if !isInit && dir != j.prevY {
				if dir == -1 {
					j.emit(PadUp)
				} else if dir == 1 {
					j.emit(PadDown)
				}
			}
			j.prevY = dir
		}
		j.mu.Unlock()
	}
}

// Axis retorna os valores normalizados (-1.0 a 1.0) de X e Y.
func (j *Joystick) Axis() (float64, float64) {
	if j == nil {
		return 0, 0
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.x, j.y
}

// Events retorna o canal de eventos discretos (direções e botões) para menus.
func (j *Joystick) Events() <-chan PadEvent {
	if j == nil {
		return nil
	}
	return j.events
}

// Close fecha todos os dispositivos de joystick abertos.
func (j *Joystick) Close() {
	if j == nil {
		return
	}
	for _, f := range j.files {
		_ = f.Close()
	}
}
