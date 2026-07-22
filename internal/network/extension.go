package network

func parseExtensionMessage(
	message []byte,
) (event string, extensionId byte, payload interface{}, err error) {
	extensionId = message[5]
	switch extensionId {
	case 0:
		return "extension-handshake", extensionId, parseExtensionHandshake(message), nil
	default:
		return "extension-metadata-piece", extensionId, message[6:], nil
	}
}
