package main

// Closed list of locally reviewed, fixed, read-only profiles. New profiles
// require explicit code review and a distinct local consent field.
func diagnosticScope(op string) (string, bool) {
	switch op {
	case "PATHMAP":
		return "Vier feste Projektziele und deren relative Pfade/Prüfsummen; keine allgemeine Dateisuche.", true
	case "PRINTWERK_LOG":
		return "Nur zwei fest benannte PrintWerk-Fehlversuchsprotokolle; keine Rohlogs oder privaten Pfade.", true
	case "APP_INVENTORY":
		return "Windows-Uninstall-Register und bekannte Programmordner eigener Projekte; nur begrenzte Kandidatennamen, Versionen und relative Programmordner. Keine Löschfreigabe.", true
	}
	return "", false
}
func diagnosticApproved(c desktopConfig, op string) bool {
	switch op {
	case "PATHMAP":
		return c.PathmapApproved
	case "PRINTWERK_LOG":
		return c.PrintwerkLogApproved
	case "APP_INVENTORY":
		return c.AppInventoryApproved
	}
	return false
}
func approveDiagnostic(c *desktopConfig, op string) bool {
	switch op {
	case "PATHMAP":
		c.PathmapApproved = true
	case "PRINTWERK_LOG":
		c.PrintwerkLogApproved = true
	case "APP_INVENTORY":
		c.AppInventoryApproved = true
	default:
		return false
	}
	return true
}
func revokeDiagnostics(c *desktopConfig) {
	c.PathmapApproved = false
	c.PrintwerkLogApproved = false
	c.AppInventoryApproved = false
}
