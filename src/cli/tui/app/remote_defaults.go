package app

import "evault/src/models"

func withRemoteDefaults(cfg models.TUIConfig, st RemoteModeState) RemoteModeState {
	st.EnableWrites = cfg.EnableWrites
	st.MappingsPath = defaultMappingsPath(cfg.RootDir)
	if st.Mappings == nil {
		st.Mappings = make(map[string]models.SecretMapping)
	}
	st.Confirm = NewConfirmModal()

	mappings, err := loadMappingsIfExists(st.MappingsPath)
	if err == nil && len(mappings) > 0 {
		st.Mappings = mappings
	} else if err != nil {
		st.Status = sanitizeStatus(err)
	}
	return st
}
