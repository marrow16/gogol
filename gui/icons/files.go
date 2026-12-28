package icons

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/png"
)

//go:embed backward.png
var backward []byte

//go:embed backward.dk.png
var backwardDark []byte

//go:embed burger.png
var burger []byte

//go:embed burger.dk.png
var burgerDark []byte

//go:embed close.png
var closeIcon []byte

//go:embed close.dk.png
var closeIconDark []byte

//go:embed copy.png
var copyIcon []byte

//go:embed copy.dk.png
var copyIconDark []byte

//go:embed pause.png
var pause []byte

//go:embed pause.dk.png
var pauseDark []byte

//go:embed play.png
var play []byte

//go:embed play.dk.png
var playDark []byte

//go:embed plus.png
var plus []byte

//go:embed plus.dk.png
var plusDark []byte

//go:embed minus.png
var minus []byte

//go:embed minus.dk.png
var minusDark []byte

//go:embed refresh.png
var refresh []byte

//go:embed refresh.dk.png
var refreshDark []byte

//go:embed reverse.png
var reverse []byte

//go:embed reverse.dk.png
var reverseDark []byte

//go:embed skip-backward.png
var skipBackward []byte

//go:embed skip-backward.dk.png
var skipBackwardDark []byte

//go:embed skip-forward.png
var skipForward []byte

//go:embed skip-forward.dk.png
var skipForwardDark []byte

//go:embed step.png
var step []byte

//go:embed step.dk.png
var stepDark []byte

//go:embed stop.png
var stop []byte

//go:embed stop.dk.png
var stopDark []byte

//go:embed zoomIn.png
var zoomIn []byte

//go:embed zoomIn.dk.png
var zoomInDark []byte

//go:embed zoomOut.png
var zoomOut []byte

//go:embed zoomOut.dk.png
var zoomOutDark []byte

//go:embed search.png
var search []byte

//go:embed search.dk.png
var searchDark []byte

//go:embed folder.png
var folder []byte

//go:embed fileRLE.png
var fileRLE []byte

//go:embed fileIMG.png
var fileIMG []byte

//go:embed fileJSON.png
var fileJSON []byte

//go:embed fileJSON.dk.png
var fileJSONDark []byte

//go:embed fileTXT.png
var fileTXT []byte

//go:embed fileTXT.dk.png
var fileTXTDark []byte

//go:embed button-0.png
var button0 []byte

//go:embed button-0.dk.png
var button0Dark []byte

//go:embed button-1.png
var button1 []byte

//go:embed button-1.dk.png
var button1Dark []byte

//go:embed button-2.png
var button2 []byte

//go:embed button-2.dk.png
var button2Dark []byte

//go:embed button-3.png
var button3 []byte

//go:embed button-3.dk.png
var button3Dark []byte

//go:embed button-4.png
var button4 []byte

//go:embed button-4.dk.png
var button4Dark []byte

//go:embed button-5.png
var button5 []byte

//go:embed button-5.dk.png
var button5Dark []byte

//go:embed button-6.png
var button6 []byte

//go:embed button-6.dk.png
var button6Dark []byte

//go:embed button-7.png
var button7 []byte

//go:embed button-7.dk.png
var button7Dark []byte

//go:embed button-8.png
var button8 []byte

//go:embed button-8.dk.png
var button8Dark []byte

//go:embed button-9.png
var button9 []byte

//go:embed button-9.dk.png
var button9Dark []byte

//go:embed button-a.png
var buttonA []byte

//go:embed button-a.dk.png
var buttonADark []byte

//go:embed button-b.png
var buttonB []byte

//go:embed button-b.dk.png
var buttonBDark []byte

//go:embed button-c.png
var buttonC []byte

//go:embed button-c.dk.png
var buttonCDark []byte

//go:embed button-d.png
var buttonD []byte

//go:embed button-d.dk.png
var buttonDDark []byte

//go:embed button-e.png
var buttonE []byte

//go:embed button-e.dk.png
var buttonEDark []byte

//go:embed button-f.png
var buttonF []byte

//go:embed button-f.dk.png
var buttonFDark []byte

//go:embed button-g.png
var buttonG []byte

//go:embed button-g.dk.png
var buttonGDark []byte

//go:embed button-h.png
var buttonH []byte

//go:embed button-h.dk.png
var buttonHDark []byte

//go:embed button-i.png
var buttonI []byte

//go:embed button-i.dk.png
var buttonIDark []byte

//go:embed button-j.png
var buttonJ []byte

//go:embed button-j.dk.png
var buttonJDark []byte

//go:embed button-k.png
var buttonK []byte

//go:embed button-k.dk.png
var buttonKDark []byte

//go:embed button-l.png
var buttonL []byte

//go:embed button-l.dk.png
var buttonLDark []byte

//go:embed button-m.png
var buttonM []byte

//go:embed button-m.dk.png
var buttonMDark []byte

//go:embed button-n.png
var buttonN []byte

//go:embed button-n.dk.png
var buttonNDark []byte

//go:embed button-o.png
var buttonO []byte

//go:embed button-o.dk.png
var buttonODark []byte

//go:embed button-p.png
var buttonP []byte

//go:embed button-p.dk.png
var buttonPDark []byte

//go:embed button-q.png
var buttonQ []byte

//go:embed button-q.dk.png
var buttonQDark []byte

//go:embed button-r.png
var buttonR []byte

//go:embed button-r.dk.png
var buttonRDark []byte

//go:embed button-s.png
var buttonS []byte

//go:embed button-s.dk.png
var buttonSDark []byte

//go:embed button-t.png
var buttonT []byte

//go:embed button-t.dk.png
var buttonTDark []byte

//go:embed button-u.png
var buttonU []byte

//go:embed button-u.dk.png
var buttonUDark []byte

//go:embed button-v.png
var buttonV []byte

//go:embed button-v.dk.png
var buttonVDark []byte

//go:embed button-w.png
var buttonW []byte

//go:embed button-w.dk.png
var buttonWDark []byte

//go:embed button-x.png
var buttonX []byte

//go:embed button-x.dk.png
var buttonXDark []byte

//go:embed button-y.png
var buttonY []byte

//go:embed button-y.dk.png
var buttonYDark []byte

//go:embed button-z.png
var buttonZ []byte

//go:embed button-z.dk.png
var buttonZDark []byte

//go:embed button-gamma.png
var buttonGamma []byte

//go:embed button-gamma.dk.png
var buttonGammaDark []byte

//go:embed button-delta.png
var buttonDelta []byte

//go:embed button-delta.dk.png
var buttonDeltaDark []byte

//go:embed button-theta.png
var buttonTheta []byte

//go:embed button-theta.dk.png
var buttonThetaDark []byte

//go:embed button-lambda.png
var buttonLambda []byte

//go:embed button-lambda.dk.png
var buttonLambdaDark []byte

//go:embed button-xi.png
var buttonXi []byte

//go:embed button-xi.dk.png
var buttonXiDark []byte

//go:embed button-pi.png
var buttonPi []byte

//go:embed button-pi.dk.png
var buttonPiDark []byte

//go:embed button-sigma.png
var buttonSigma []byte

//go:embed button-sigma.dk.png
var buttonSigmaDark []byte

//go:embed button-phi.png
var buttonPhi []byte

//go:embed button-phi.dk.png
var buttonPhiDark []byte

//go:embed button-psi.png
var buttonPsi []byte

//go:embed button-psi.dk.png
var buttonPsiDark []byte

//go:embed button-omega.png
var buttonOmega []byte

//go:embed button-omega.dk.png
var buttonOmegaDark []byte

//go:embed pin.png
var pin []byte

//go:embed pin.dk.png
var pinDark []byte

//go:embed unpin.png
var unpin []byte

//go:embed unpin.dk.png
var unpinDark []byte

var (
	Backward     = mustSwappableImage(backward, backwardDark)
	Burger       = mustSwappableImage(burger, burgerDark)
	Button0      = mustSwappableImage(button0, button0Dark)
	Button1      = mustSwappableImage(button1, button1Dark)
	Button2      = mustSwappableImage(button2, button2Dark)
	Button3      = mustSwappableImage(button3, button3Dark)
	Button4      = mustSwappableImage(button4, button4Dark)
	Button5      = mustSwappableImage(button5, button5Dark)
	Button6      = mustSwappableImage(button6, button6Dark)
	Button7      = mustSwappableImage(button7, button7Dark)
	Button8      = mustSwappableImage(button8, button8Dark)
	Button9      = mustSwappableImage(button9, button9Dark)
	ButtonA      = mustSwappableImage(buttonA, buttonADark)
	ButtonB      = mustSwappableImage(buttonB, buttonBDark)
	ButtonC      = mustSwappableImage(buttonC, buttonCDark)
	ButtonD      = mustSwappableImage(buttonD, buttonDDark)
	ButtonE      = mustSwappableImage(buttonE, buttonEDark)
	ButtonF      = mustSwappableImage(buttonF, buttonFDark)
	ButtonG      = mustSwappableImage(buttonG, buttonGDark)
	ButtonH      = mustSwappableImage(buttonH, buttonHDark)
	ButtonI      = mustSwappableImage(buttonI, buttonIDark)
	ButtonJ      = mustSwappableImage(buttonJ, buttonJDark)
	ButtonK      = mustSwappableImage(buttonK, buttonKDark)
	ButtonL      = mustSwappableImage(buttonL, buttonLDark)
	ButtonM      = mustSwappableImage(buttonM, buttonMDark)
	ButtonN      = mustSwappableImage(buttonN, buttonNDark)
	ButtonO      = mustSwappableImage(buttonO, buttonODark)
	ButtonP      = mustSwappableImage(buttonP, buttonPDark)
	ButtonQ      = mustSwappableImage(buttonQ, buttonQDark)
	ButtonR      = mustSwappableImage(buttonR, buttonRDark)
	ButtonS      = mustSwappableImage(buttonS, buttonSDark)
	ButtonT      = mustSwappableImage(buttonT, buttonTDark)
	ButtonU      = mustSwappableImage(buttonU, buttonUDark)
	ButtonV      = mustSwappableImage(buttonV, buttonVDark)
	ButtonW      = mustSwappableImage(buttonW, buttonWDark)
	ButtonX      = mustSwappableImage(buttonX, buttonXDark)
	ButtonY      = mustSwappableImage(buttonY, buttonYDark)
	ButtonZ      = mustSwappableImage(buttonZ, buttonZDark)
	ButtonGamma  = mustSwappableImage(buttonGamma, buttonGammaDark)
	ButtonDelta  = mustSwappableImage(buttonDelta, buttonDeltaDark)
	ButtonTheta  = mustSwappableImage(buttonTheta, buttonThetaDark)
	ButtonLambda = mustSwappableImage(buttonLambda, buttonLambdaDark)
	ButtonXi     = mustSwappableImage(buttonXi, buttonXiDark)
	ButtonPi     = mustSwappableImage(buttonPi, buttonPiDark)
	ButtonSigma  = mustSwappableImage(buttonSigma, buttonSigmaDark)
	ButtonPhi    = mustSwappableImage(buttonPhi, buttonPhiDark)
	ButtonPsi    = mustSwappableImage(buttonPsi, buttonPsiDark)
	ButtonOmega  = mustSwappableImage(buttonOmega, buttonOmegaDark)
	Close        = mustSwappableImage(closeIcon, closeIconDark)
	Copy         = mustSwappableImage(copyIcon, copyIconDark)
	Pause        = mustSwappableImage(pause, pauseDark)
	Play         = mustSwappableImage(play, playDark)
	Plus         = mustSwappableImage(plus, plusDark)
	Minus        = mustSwappableImage(minus, minusDark)
	Refresh      = mustSwappableImage(refresh, refreshDark)
	Reverse      = mustSwappableImage(reverse, reverseDark)
	Search       = mustSwappableImage(search, searchDark)
	SkipBackward = mustSwappableImage(skipBackward, skipBackwardDark)
	SkipForward  = mustSwappableImage(skipForward, skipForwardDark)
	Step         = mustSwappableImage(step, stepDark)
	Stop         = mustSwappableImage(stop, stopDark)
	ZoomIn       = mustSwappableImage(zoomIn, zoomInDark)
	ZoomOut      = mustSwappableImage(zoomOut, zoomOutDark)
	Pin          = mustSwappableImage(pin, pinDark)
	UnPin        = mustSwappableImage(unpin, unpinDark)

	Names = map[string]image.Image{
		"backward":     Backward,
		"burger":       Burger,
		"0":            Button0,
		"1":            Button1,
		"2":            Button2,
		"3":            Button3,
		"4":            Button4,
		"5":            Button5,
		"6":            Button6,
		"7":            Button7,
		"8":            Button8,
		"9":            Button9,
		"A":            ButtonA,
		"B":            ButtonB,
		"C":            ButtonC,
		"D":            ButtonD,
		"E":            ButtonE,
		"F":            ButtonF,
		"G":            ButtonG,
		"H":            ButtonH,
		"I":            ButtonI,
		"J":            ButtonJ,
		"K":            ButtonK,
		"L":            ButtonL,
		"M":            ButtonM,
		"N":            ButtonN,
		"O":            ButtonO,
		"P":            ButtonP,
		"Q":            ButtonQ,
		"R":            ButtonR,
		"S":            ButtonS,
		"T":            ButtonT,
		"U":            ButtonU,
		"V":            ButtonV,
		"W":            ButtonW,
		"X":            ButtonX,
		"Y":            ButtonY,
		"Z":            ButtonZ,
		"Gamma":        ButtonGamma,
		"Delta":        ButtonDelta,
		"Theta":        ButtonTheta,
		"Lambda":       ButtonLambda,
		"Xi":           ButtonXi,
		"Pi":           ButtonPi,
		"Sigma":        ButtonSigma,
		"Phi":          ButtonPhi,
		"Psi":          ButtonPsi,
		"Omega":        ButtonOmega,
		"close":        Close,
		"copy":         Copy,
		"pause":        Pause,
		"play":         Play,
		"plus":         Plus,
		"minus":        Minus,
		"refresh":      Refresh,
		"reverse":      Reverse,
		"search":       Search,
		"skipBackward": SkipBackward,
		"skipForward":  SkipForward,
		"step":         Step,
		"stop":         Stop,
		"zoomIn":       ZoomIn,
		"zoomOut":      ZoomOut,
		"pin":          Pin,
		"unpin":        UnPin,
	}
	Folder   = mustImage(folder)
	FileRLE  = mustImage(fileRLE)
	FileIMG  = mustImage(fileIMG)
	FileJSON = mustSwappableImage(fileJSON, fileJSONDark)
	FileTXT  = mustSwappableImage(fileTXT, fileTXTDark)
)

var dark = false

func SetDark(b bool) {
	dark = b
}

func mustSwappableImage(normal []byte, dark []byte) image.Image {
	nImg, _, err := image.Decode(bytes.NewReader(normal))
	if err != nil {
		panic(err)
	}
	dImg, _, err := image.Decode(bytes.NewReader(dark))
	if err != nil {
		panic(err)
	}
	return &swappableImage{
		normal: nImg,
		dark:   dImg,
	}
}

// swappableImage implements image.Image and contains the icon in normal and dark
//
// Thus, the image can be used and, when SetDark is applied, the appropriate themed image is used
type swappableImage struct {
	normal image.Image
	dark   image.Image
}

func (s *swappableImage) ColorModel() color.Model {
	if dark {
		return s.dark.ColorModel()
	}
	return s.normal.ColorModel()
}

func (s *swappableImage) Bounds() image.Rectangle {
	if dark {
		return s.dark.Bounds()
	}
	return s.normal.Bounds()
}

func (s *swappableImage) At(x, y int) color.Color {
	if dark {
		return s.dark.At(x, y)
	}
	return s.normal.At(x, y)
}

func mustImage(data []byte) image.Image {
	if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
		return img
	} else {
		panic(err)
	}
}
