package voiceclient

type VoiceClient struct {
}

func (vc *VoiceClient) ParseAudioToText(requestAudioBytes []byte) []byte {

	// use voice_client method to parse may need some additional functionalities

	return []byte("parsed audio bytes to text")
}

func (vc *VoiceClient) ParseTextToAudio(responseTextBytes []byte) []byte {

	// use voice_client method to format audio response

	return []byte("formated audion bytes of response message")
}
