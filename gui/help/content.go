package help

import (
	"github.com/marrow16/gogol/gui/icons"
)

var (
	iconBackward     = icon{alt: "backward", image: icons.Backward}
	iconBurger       = icon{alt: "burger", image: icons.Burger}
	iconPause        = icon{alt: "pause", image: icons.Pause}
	iconPlay         = icon{alt: "play", image: icons.Play}
	iconSkipBackward = icon{alt: "skip-backward", image: icons.SkipBackward}
	iconSkipForward  = icon{alt: "skip-forward", image: icons.SkipForward}
	iconStep         = icon{alt: "step", image: icons.Step}
	iconZoomIn       = icon{alt: "zoom-in", image: icons.ZoomIn}
	iconZoomOut      = icon{alt: "zoom-out", image: icons.ZoomOut}
	iconA            = icon{alt: "button-a", image: icons.ButtonA}
	iconZ            = icon{alt: "button-z", image: icons.ButtonZ}
	icon0            = icon{alt: "button-0", image: icons.Button0}
	icon9            = icon{alt: "button-9", image: icons.Button9}
	iconPlus         = icon{alt: "button-plus", image: icons.Plus}
	iconMinus        = icon{alt: "button-minus", image: icons.Minus}
	iconGamma        = icon{alt: "button-Gamma", image: icons.ButtonGamma}
	iconDelta        = icon{alt: "button-Delta", image: icons.ButtonDelta}
	iconTheta        = icon{alt: "button-Theta", image: icons.ButtonTheta}
	iconLambda       = icon{alt: "button-Lambda", image: icons.ButtonLambda}
	iconXi           = icon{alt: "button-Xi", image: icons.ButtonXi}
	iconPi           = icon{alt: "button-Pi", image: icons.ButtonPi}
	iconSigma        = icon{alt: "button-Sigma", image: icons.ButtonSigma}
	iconPhi          = icon{alt: "button-Phi", image: icons.ButtonPhi}
	iconPsi          = icon{alt: "button-Psi", image: icons.ButtonPsi}
	iconOmega        = icon{alt: "button-Omega", image: icons.ButtonOmega}
	allIcons         = []icon{
		iconBackward,
		iconBurger,
		iconPause,
		iconPlay,
		iconSkipBackward,
		iconSkipForward,
		iconStep,
		iconZoomIn,
		iconZoomOut,
		iconA, iconZ, icon0, icon9, iconPlus, iconMinus,
		iconGamma, iconDelta, iconTheta, iconLambda, iconXi, iconPi, iconSigma, iconPhi, iconPsi, iconOmega,
	}
)

var contents = map[Topic]content{
	About:                contentAbout,
	CapturedPatterns:     contentCapturedPatterns,
	CollectedRules:       contentCollectedRules,
	Colors:               contentColors,
	Editor:               contentEditor,
	FileFinder:           contentFileFinder,
	GridRecipes:          contentGridRecipes,
	GridRecipesReference: contentGridRecipesReference,
	HeatMap:              contentHeatMap,
	ImportGrid:           contentImportGrid,
	Index:                contentIndex,
	Instrumentation:      contentInstrumentation,
	Keys:                 contentKeys,
	LoadPatterns:         contentLoadPatterns,
	MainMenu:             contentMainMenu,
	MetaRules:            contentMetaRules,
	MetaRulesRef:         contentMetaRulesRef,
	Patterns:             contentPatterns,
	PlacePattern:         contentPlacePattern,
	Rules:                contentRules,
	ShortCuts:            contentShortcuts,
	ShortCutsRef:         contentShortCutsRef,
	ShortCutsJsRef:       contentShortCutsJsRef,
	SizingWrapping:       contentSizingWrapping,
	StatusBar:            contentStatusBar,
	Stepping:             contentStepping,
}
