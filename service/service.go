package service

func DetectService(port int) (string, string) {
	switch port {
	case 21:
		return "FTP", "Medium Risk"
	case 22:
		return "SSH", "Safe"
	case 23:
		return "Telnet", "High Risk"
	case 80:
		return "HTTP", "Safe"
	case 443:
		return "HTTPS", "Safe"
	default:
		return "Unknown", "Unknown"
	}
}
