package connector

func (m *MetaClient) firstSyncPending() bool {
	return m.Main.Config.ThreadBackfill.BatchCount != 0 && !m.LoginMeta.BackfillCompleted
}
