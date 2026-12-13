package suricata

type ServiceGroup struct {
	EngineService
}

var EngineServiceApp = new(EngineService)

// EngineService is the gin-vue-admin style service entry for Suricata.
type EngineService struct{}

var (
	manager *Manager
	store   *Store
)

// InitEngine wires store/manager once during initialize.
func InitEngine(dataDir string) error {
	st, err := OpenStore(dataDir)
	if err != nil {
		return err
	}
	store = st
	mgr, err := NewManager(st)
	if err != nil {
		return err
	}
	manager = mgr
	return nil
}

func GetManager() *Manager { return manager }
func GetStore() *Store     { return store }
