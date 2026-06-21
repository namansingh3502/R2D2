package voiceclient

type VoiceClient struct {
}

func (vc *VoiceClient) parse_audio_to_text(request_audio_bytes []byte) []byte {

	// use voice_client method to parse may need some additional functionalities

	return []byte("parsed audio bytes to text")
}

func (vc *VoiceClient) parse_text_to_audio(response_text_bytes []byte) []byte {

	// use voice_client method to format audio response

	return []byte("formated audion bytes of response message")
}
