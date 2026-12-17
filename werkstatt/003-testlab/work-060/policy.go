package main

const (
	policyPathmap uint32 = 1 << iota
	policyInventory
	policyLog
	policyAdminRequest
	policyPSUser  // run PowerShell jobs without asking
	policyPSAdmin // run administrator PowerShell jobs without asking
	policyMask = policyPathmap | policyInventory | policyLog | policyAdminRequest | policyPSUser | policyPSAdmin
)

func policyBits(c desktopConfig) uint32 {
	var b uint32
	if c.PathmapApproved {
		b |= policyPathmap
	}
	if c.AppInventoryApproved {
		b |= policyInventory
	}
	if c.PrintwerkLogApproved {
		b |= policyLog
	}
	if c.AdminInstallRequests {
		b |= policyAdminRequest
	}
	if c.PSAutoUser {
		b |= policyPSUser
	}
	if c.PSAutoAdmin {
		b |= policyPSAdmin
	}
	return b
}
func applyPolicy(c *desktopConfig, b uint32) bool {
	if b & ^policyMask != 0 {
		return false
	}
	c.PathmapApproved = b&policyPathmap != 0
	c.AppInventoryApproved = b&policyInventory != 0
	c.PrintwerkLogApproved = b&policyLog != 0
	c.AdminInstallRequests = b&policyAdminRequest != 0
	c.PSAutoUser = b&policyPSUser != 0
	c.PSAutoAdmin = b&policyPSAdmin != 0
	return true
}

// This flag permits a request to be shown; never an unattended elevation.
func allowInstallRequest(c desktopConfig, t toolSpec) bool {
	return installScope(t) != "machine" || c.AdminInstallRequests
}
