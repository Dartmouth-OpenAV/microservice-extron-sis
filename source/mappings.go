package main

// enum-like convention for device categories
type DeviceType string

const (
	deviceTypeAudioProcessor        DeviceType = "Audio Processor"
	deviceTypeCollaborationSystems  DeviceType = "Collaboration Systems"
	deviceTypeCollaborationSwitcher DeviceType = "Collaboration Switcher"
	deviceTypeDistributionAmplifier DeviceType = "Distribution Amplifier"
	deviceTypeMatrixSwitcher        DeviceType = "Matrix Switcher"
	deviceTypePowerController       DeviceType = "Power Controller"
	deviceTypeScaler                DeviceType = "Scaler"
	deviceTypeStreamingMedia        DeviceType = "Streaming Media"
	deviceTypeSwitcher              DeviceType = "Switcher"
	deviceTypeUnknown               DeviceType = "unknown"
)

// Mappings //
var errorResponsesMap = map[string]string{
	"E01": "Invalid input number",
	"E06": "Invalid input during auto-input switching",
	"E10": "Invalid command",
	"E11": "Invalid preset number",
	"E12": "Invalid output or port number",
	"E13": "Invalid value / paramater",
	"E14": "Invalid command for this configuration",
	"E17": "Invalid command for signal type",
	"E18": "System timed out",
	"E22": "Busy",
	"E24": "Privilege violation",
	"E25": "Device not present",
	"E26": "Maximum number of connections exceeded",
	"E28": "Bad name or file not found",
	"E31": "Attempt to break port pass-through when not set",
	"E33": "Bad file type for logo",
	"E35": "User account does not exist",
}

// These can be called as endpoints but may not be part of OpenAV spec
// Not all devices respond correctly because commands can vary from device to device
var publicGetCmdEndpoints = map[string]string{
	"firmwareversion":      "Q\r", // is the only known universal command across all products
	"temperature":          "W20STAT\r",
	"partnumber":           "N\r",
	"modelname":            "I\r",
	"modeldescription":     "2I\r",
	"systemstatus":         "S\r",
	"systemmemoryusage":    "3I\r",
	"videooutputmutes":     "\x1BVM\r",
	"viewlockstatus":       "X\r",
	"serialnumber":         "99I\r",
	"macaddress":           "98I\r",
	"ipaddress":            "\x1BCI\r",
	"openconnections":      "\x1BCC\r",
	"systemprocessorusage": "11I\r",
	"viewpowersavemode":    "\x1BPSAV\r",

	"viewglobalmute":        "B\r", // non-matrix
	"viewloopoutinput":      "\x1BLOUT\r",
	"viewinputname":         "\x1B%sNI\r",    // arg1: input name
	"queryhdcpinputstatus":  "\x1BI%sHDCP\r", // arg1: input name
	"queryhdcpoutputstatus": "\x1BO%sHDCP\r", // arg1: output name
}

// These can be called as endpoints but may not be part of OpenAV spec
var publicSetCmdEndpoints = map[string]string{
	"lockallfrontpanelfunctions":      "1X\r",
	"lockadvancedfrontpanelfunctions": "2X\r",
	"unlockallfrontpanelfunctions":    "0X\r",
}

// OpenAV spec get endpoint names with mappings for different device types

var internalGetCmdMap = map[string]map[DeviceType]string{
	"inputstatus": {
		deviceTypeMatrixSwitcher:        "0LS\r",
		deviceTypeScaler:                "\x1B0LS\r",
		deviceTypeDistributionAmplifier: "\x1BLS\r",
		deviceTypeSwitcher:              "\x1BLS\r",
	},
	"videoroute": {
		deviceTypeMatrixSwitcher: "%s%%\r", // arg1: output name
		deviceTypeScaler:         "&\r",
		deviceTypeSwitcher:       "!\r",
	},
	"audioandvideoroute": {
		deviceTypeScaler: "!\r",
	},
	//"audioroute": {
	//	DeviceTypeMatrixSwitcher: "%s$\r", // arg1: output name
	//	DeviceTypeScaler:         "$\r",
	//},
	"audiomute": {
		deviceTypeMatrixSwitcher: "%s*B\r",        // arg1: output name
		deviceTypeScaler:         "\x1BD%sGRPM\r", // arg1: X48 group number
		deviceTypeSwitcher:       "\x1BAFMT\r",
	},
	"videomute": {
		deviceTypeMatrixSwitcher:        "\x1BVM\r",
		deviceTypeScaler:                "%s*B\r",
		deviceTypeSwitcher:              "B\r",
		deviceTypeDistributionAmplifier: "B\r",
	},
	"volume": {
		deviceTypeScaler: "\x1BD%sGRPM\r", // arg1: x46 volume group number.  Does not work with 1804
	},
	"matrixmute": {
		deviceTypeAudioProcessor: "\x1BM%sAU\r", // arg1: Object ID Number (mixpoint)
	},
	"matrixvolume": {
		deviceTypeAudioProcessor: "\x1BG%sAU\r", // arg1: Object ID Number (mixpoint)
	},

	//"viewvideoinput":          "&\r",       // non-matrix
	//"viewcurrentinput":        "!\r",       // non-matrix

	//"viewallvideoties":        "\x1B0*1*1VC\r", // matrix
	//"viewallaudioties":        "\x1B0*1*2VC\r", // matrix

	//"readvideooutputtie":      "%s%%\r",        // arg1: output name, matrix

	//"viewmutestatus":          "%s*B\r",        // non-matrix

	//"viewoutputvideomutes":    "\x1BVM\r",      // matrix
}

// TODO
var internalSetCmdMap = map[string]map[DeviceType]string{
	"videoroute": {
		deviceTypeMatrixSwitcher: "%s*%s%%\r", // arg1: input name | arg2: output name
		deviceTypeScaler:         "%s&\r",     // FIXME: 1808 is different | arg1: input name
	},
	"audioandvideoroute": {
		deviceTypeMatrixSwitcher: "%s*%s!\r", // arg1: input name | arg2: output name
		deviceTypeScaler:         "%s!\r",    // FIXME: 1808 is different | arg1: input name
		deviceTypeSwitcher:       "%s!\r",    // arg1: input name
	},
	"videomute": {
		deviceTypeMatrixSwitcher:        "%s*%sB\r", // arg1: output name
		deviceTypeScaler:                "%s*%sB\r", // arg1: output name
		deviceTypeSwitcher:              "%sB\r",
		deviceTypeDistributionAmplifier: "%s*%sB\r",
	},
	"videosyncmute": {
		deviceTypeMatrixSwitcher:        "%s*2B\r", // arg1: output name
		deviceTypeScaler:                "%s*2B\r",
		deviceTypeSwitcher:              "2B\r",
		deviceTypeDistributionAmplifier: "%s*2B\r",
	},
	"audiomute": {
		deviceTypeSwitcher:              "\x1B%sAFMT\r",     // arg1: mute state (1,0)
		deviceTypeScaler:                "\x1BD%s*%sGRPM\r", // arg1: X48 mute group number, arg2 mute state (1,0)
		deviceTypeDistributionAmplifier: "\x1B%s*%sAFMT\r",  // arg1: output name, arg2: mute state (1,0)
	},
	"volume": {
		deviceTypeScaler: "\x1BD%s*%sGRPM\r", // arg1: x46 volume group number, arg2: x47 value (-1000 to 12)
	},
	"matrixmute": {
		deviceTypeAudioProcessor: "\x1BM%s*%sAU\r", // arg1: Object ID Number, arg2: mute (1) or unmute (0)
	},
	"matrixvolume": {
		deviceTypeAudioProcessor: "\x1BG%s*%sAU\r", // arg1: Object ID Number, arg2: level in tenths of decibels (-1000 to 120)
	},

	//"globalvideomute":        "1*B\r",
	//"globalvideoandsyncmute": "2*B\r",
	//"globalvideounmute":      "0*B\r",

	//"audioandvideoroute": "%s!\r",        // arg1: input name, non-matrix
	//"videoroute":         "%s&\r",        // arg1: input name, non-matrix
	//"audioroute":         "%s$\r",        // arg1: input name, non-matrix
	//"setloopoutinput":    "\x1B%sLOUT\r", // arg1: input name

	//"tieaudioandvideoroute": "%s*%s!\r", // arg1: input name | arg2: output name, matrix
	//"tieaudioroute":         "%s*%s$\r", // arg1: input name | arg2: output name, matrix

	//"mutevideooutput":   "%s*1B\r", // arg1: output name
	//"mutevideoandsync":  "%s*2B\r", // arg1: output name
	//"unmutevideooutput": "%s*0B\r", // arg1: output name
}

// Maps get endpoints to get functions so we can call them dynamically.
// Make sure all future endpoints are added here.
// function args are socketKey, endpoint, arg1, arg2, arg3
var getFunctionsMap = map[string]func(string, string, string, string, string) (string, error){
	"power":              notImplemented, // TODO
	"volume":             getVolumeDo,
	"videoroute":         getVideoRouteDo,
	"audioandvideoroute": getAudioAndVideoRouteDo,
	"audiomute":          getAudioMuteDo,
	"videomute":          getVideoMuteDo,
	"audioandvideomute":  notImplemented, // TODO
	"inputstatus":        getInputStatusDo,
	"occupancystatus":    notImplemented, // TODO
	"matrixmute":         getMatrixMuteDo,
	"matrixvolume":       getMatrixVolumeDo,
	"setstate":           notImplemented, // TODO
}

// Maps set endpoints to set functions so we can call them dynamically.
// Make sure all future endpoints are added here.
// function args are socketKey, endpoint, arg1, arg2, arg3
var setFunctionsMap = map[string]func(string, string, string, string, string) (string, error){
	"power":              notImplemented, // TODO
	"volume":             setVolumeDo,
	"videoroute":         setVideoRouteDo,
	"audioandvideoroute": setAudioAndVideoRoute,
	"audiomute":          setAudioMuteDo,
	"videomute":          setVideoMuteDo,
	//"videosyncmute":      setVideoSyncMuteDo,
	"audioandvideomute": notImplemented, // TODO
	"matrixmute":        setMatrixMuteDo,
	"matrixvolume":      setMatrixVolumeDo,
	"setstate":          notImplemented, // TODO
	"triggerstate":      notImplemented, // TODO
	"timedtriggerstate": notImplemented, // TODO
}

// Input or Output Names : Index of where to find them in string returns (ex: video mute)
type videoIO_Map struct {
	inputs  map[string]int
	outputs map[string]int
}

var crossPoint84Map = videoIO_Map{
	inputs: map[string]int{
		"1": 0,
		"2": 1,
		"3": 2,
		"4": 3,
		"5": 4,
		"6": 5,
		"7": 6,
		"8": 7,
	},
	outputs: map[string]int{
		"1":  0,
		"2":  1,
		"3A": 2,
		"3B": 3,
		"4A": 4,
		"4B": 5,
	},
}

var crossPoint86Map = videoIO_Map{
	inputs: map[string]int{
		"1": 0,
		"2": 1,
		"3": 2,
		"4": 3,
		"5": 4,
		"6": 5,
		"7": 6,
		"8": 7,
	},
	outputs: map[string]int{
		"1":  0,
		"2":  1,
		"3A": 2,
		"3B": 3,
		"4A": 4,
		"4B": 5,
		"5":  6,
		"6":  7,
	},
}

var crossPoint108Map = videoIO_Map{
	inputs: map[string]int{
		"1":  0,
		"2":  1,
		"3":  2,
		"4":  3,
		"5":  4,
		"6":  5,
		"7":  6,
		"8":  7,
		"9":  8,
		"10": 9,
	},
	outputs: map[string]int{
		"1":  0,
		"2":  1,
		"3":  2,
		"4":  3,
		"5A": 4,
		"5B": 5,
		"6A": 6,
		"6B": 7,
		"7":  8,
		"8":  9,
	},
}

// LoopOut is handled as a special case
var in180xMap = videoIO_Map{
	inputs: map[string]int{
		"1": 0,
		"2": 1,
		"3": 2,
		"4": 3,
		"5": 4,
		"6": 5,
		"7": 6,
		"8": 7,
	},
	outputs: map[string]int{
		"1A": 0,
		"1B": 1,
		// LoopOut is not in the map, it is handled separately
	},
}

// Audio group map for IN 160x scalers
// These are 'X46' variables in the manual.
var in160xGroupAudioVolumeMap = map[string]string{
	"programvolume":  "1",
	"micvolume":      "3",
	"variablevolume": "8",
}

// Audio group mute map for IN 160x scalers
// These are 'X48' variables in the manual.
var in160xGroupAudioMuteMap = map[string]string{
	"programmute": "2",
	"micmute":     "4",
	"outputmute":  "7",
}

// Video mute map for IN 160x scalers
// These are 'X2" variables in the manual
var in160xVideoMuteMap = map[string]string{
	"1A": "1", // HDMI
	"1B": "2", // HDMI
	"1C": "3", // DTP / HDbT output
}
