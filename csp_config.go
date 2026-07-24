package servermanager

import (
	"path/filepath"

	"github.com/cj123/formulate"
	"github.com/cj123/ini"
)

type CSPExtraOptions struct {
	CustomShaderPatch FormHeading `ini:"-" json:"-" input:"heading"`

	ExtraRules         CSPExtraRules         `ini:"EXTRA_RULES"`
	PitsSpeedLimiter   CSPPitsSpeedLimiter   `ini:"PITS_SPEED_LIMITER"`
	ExtraTweaks        CSPExtraTweaks        `ini:"EXTRA_TWEAKS"`
	CustomPhysics      CSPCustomPhysics      `ini:"CUSTOM_PHYSICS"`
	CustomColor        CSPCustomColor        `ini:"CUSTOM_COLOR"`
	Chat               CSPChat               `ini:"CHAT"`
}

type CSPExtraRules struct {
	AllowWrongWay                     formulate.BoolNumber `ini:"ALLOW_WRONG_WAY" help:"Allow cars to drive either way."`
	DisableRainPhysics                formulate.BoolNumber `ini:"DISABLE_RAIN_PHYSICS" help:"Set to ON to disable rain physics."`
	NoBackToPits                      formulate.BoolNumber `ini:"NO_BACK_TO_PITS" help:"Disallow back-to-pits AC command and 'back to pits' in pause menu."`
	NoBackToPitsOutsideOfPits         formulate.BoolNumber `ini:"NO_BACK_TO_PITS_OUTSIDE_OF_PITS" help:"Same as above, but only if the car is not in its pit box."`
	InvalidateLapTimeInPits           formulate.BoolNumber `ini:"INVALIDATE_LAP_TIME_IN_PITS" help:"Invalidate lap time if the car ever goes through pits."`
	RequireNewLapForDriveThrough      formulate.BoolNumber `ini:"REQUIRE_NEW_LAP_FOR_DRIVETHROUGH_PENALTY" help:"If set, drivers getting a drive-through penalty won't be able to just reverse back and serve it immediately."`
	HideMap                           formulate.BoolNumber `ini:"HIDE_MAP" help:"Hides default AC map app (users could still use third-party apps)."`
	DisableAutoBraking                formulate.BoolNumber `ini:"DISABLE_AUTOBRAKING" help:"Enable the physics experiment to disable the autobrake."`
	SurfacesFX                        formulate.BoolNumber `ini:"SURFACES_FX" help:"Enable the SurfacesFX module."`
}

type CSPPitsSpeedLimiter struct {
	DisableForced                     formulate.BoolNumber `ini:"DISABLE_FORCED" help:"Disable forced pits speed limiter."`
	KeepCollisions                    formulate.BoolNumber `ini:"KEEP_COLLISIONS" help:"Activate collisions between cars in pits."`
}

type CSPExtraTweaks struct {
	ForceHeadlights                   formulate.BoolNumber `ini:"FORCE_HEADLIGHTS" help:"Forces headlights to stay on."`
	ShowDisconnected                  formulate.BoolNumber `ini:"SHOW_DISCONNECTED" help:"Show disconnected cars."`
	ActualTrackTime                   formulate.BoolNumber `ini:"ACTUAL_TRACK_TIME" help:"Set it to ON if your time scale is close to 100%."`
	VerifySteamApiIntegrity           formulate.BoolNumber `ini:"VERIFY_STEAM_API_INTEGRITY" help:"Set to ON to verify integrity of steam_api64.dll."`
}

type CSPCustomPhysics struct {
	RealMass                          formulate.BoolNumber `ini:"REAL_MASS" help:"Set to ON to set real mass for rigid bodies of remote cars, helping with collisions."`
	ExtrapolateState                  formulate.BoolNumber `ini:"EXTRAPOLATE_STATE" help:"Experimental option making all remote cars move smoother."`
}

type CSPCustomColor struct {
	AllowInPits                       formulate.BoolNumber `ini:"ALLOW_IN_PITS" help:"Allows changing car color in pits with a color picker."`
	AllowEverywhere                   formulate.BoolNumber `ini:"ALLOW_EVERYWHERE" help:"Allows changing car color anywhere."`
}

type CSPChat struct {
	ServerMessagesOnly                formulate.BoolNumber `ini:"SERVER_MESSAGES_ONLY" help:"Prevents users from sending chat messages."`
}

func (c *CSPExtraOptions) Write() error {
	f := ini.NewFile([]ini.DataSource{nil}, ini.LoadOptions{
		IgnoreInlineComment: true,
	})

	_, err := f.NewSection("DEFAULT")
	if err != nil {
		return err
	}

	sections := map[string]interface{}{
		"EXTRA_RULES":         &c.ExtraRules,
		"PITS_SPEED_LIMITER":  &c.PitsSpeedLimiter,
		"EXTRA_TWEAKS":        &c.ExtraTweaks,
		"CUSTOM_PHYSICS":      &c.CustomPhysics,
		"CUSTOM_COLOR":        &c.CustomColor,
		"CHAT":                &c.Chat,
	}

	for sectName, sectStruct := range sections {
		sect, err := f.NewSection(sectName)
		if err != nil {
			return err
		}
		err = sect.ReflectFrom(sectStruct)
		if err != nil {
			return err
		}
	}

	return f.SaveTo(filepath.Join(ServerInstallPath, ServerConfigPath, "csp_extra_options.ini"))
}

func (c *CSPExtraOptions) Read() error {
	path := filepath.Join(ServerInstallPath, ServerConfigPath, "csp_extra_options.ini")
	f, err := ini.Load(path)
	if err != nil {
		return nil
	}

	sections := map[string]interface{}{
		"EXTRA_RULES":         &c.ExtraRules,
		"PITS_SPEED_LIMITER":  &c.PitsSpeedLimiter,
		"EXTRA_TWEAKS":        &c.ExtraTweaks,
		"CUSTOM_PHYSICS":      &c.CustomPhysics,
		"CUSTOM_COLOR":        &c.CustomColor,
		"CHAT":                &c.Chat,
	}

	for sectName, sectStruct := range sections {
		sect, err := f.GetSection(sectName)
		if err == nil && sect != nil {
			err = sect.MapTo(sectStruct)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
