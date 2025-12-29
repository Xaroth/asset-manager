package assetmanager

type Config struct {
	// LocalDataPath stores data that is local to the system.
	// In a windows environment, this would equal to %LocalAppData%/Application Name
	// Example: C:\Users\Username\AppData\Local\Asset Manager
	LocalDataPath string

	// RoamingDataPath stores user-specific data that is shared between devices.
	// In a windows environment, this would equal to %AppData%/Application Name
	// Example: C:\Users\Username\AppData\Roaming\Asset Manager
	RoamingDataPath string
}

func NewConfig() *Config {
	return &Config{
		LocalDataPath:   DefaultLocalDataPath,
		RoamingDataPath: DefaultRoamingpDataPath,
	}
}
