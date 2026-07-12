package v1

func (s *ReachCallbackReply) Body() []byte {
	return []byte(s.Message)
}

func (s *ReachCallbackReply) ContentType() string {
	return "application/json"
}

func (s *IVRCallbackReply) Body() []byte {
	return []byte(s.Message)
}

func (s *IVRCallbackReply) ContentType() string {
	return "application/json"
}

func (s *RCSCallbackReply) Body() []byte {
	return []byte(s.Message)
}

func (s *RCSCallbackReply) ContentType() string {
	return "application/json"
}

func (s *TurboRewardRequest) SetBody(data []byte) {
	s.Body = data
}

func (s *ActionRequest) SetBody(data []byte) {
	s.Body = data
}

func (s *TurboRewardReply) Body() []byte {
	return []byte(s.Message)
}

func (s *TurboRewardReply) ContentType() string {
	return "plain/text"
}

func (s *TurboCampaignPushRequest) SetBody(data []byte) {
	s.Body = data
}

func (s *TurboCampaignPushReply) Body() []byte {
	return []byte(s.Message)
}

func (s *TurboCampaignPushReply) ContentType() string {
	return "plain/text"
}
