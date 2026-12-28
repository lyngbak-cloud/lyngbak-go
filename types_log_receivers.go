package lyngbak

import "time"

type LogReceiver struct {
	UUID          string                  `json:"uuid"`
	Name          string                  `json:"name"`
	Kind          string                  `json:"kind"`
	Enabled       *bool                   `json:"enabled"`
	DefaultOn     *bool                   `json:"default_on"`
	Sources       []string                `json:"sources"`
	Endpoint      *string                 `json:"endpoint"`
	TargetAppUUID *string                 `json:"target_app_uuid"`
	TargetPort    *int                    `json:"target_port"`
	TargetScheme  *string                 `json:"target_scheme"`
	Settings      *LogReceiverSettings    `json:"settings"`
	Credentials   *LogReceiverCredentials `json:"credentials"`
	CACertificate *string                 `json:"ca_certificate"`
	TLSServerName *string                 `json:"tls_server_name"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

type LogReceiverSettings struct {
	Index     string `json:"index"`
	Mode      string `json:"mode"`
	Pipeline  string `json:"pipeline"`
	ParseJSON bool   `json:"parse_json"`
	JSONField string `json:"json_field"`
}

type LogReceiverCredentials struct {
	Type string   `json:"type"`
	Set  []string `json:"set"`
}

type LogReceiverTest struct {
	Regions []string `json:"regions"`
}

type LogReceiverSettingsRequest struct {
	Index     *string `json:"index,omitempty"`
	Mode      *string `json:"mode,omitempty"`
	Pipeline  *string `json:"pipeline,omitempty"`
	ParseJSON *bool   `json:"parse_json,omitempty"`
	JSONField *string `json:"json_field,omitempty"`
}

type LogReceiverCredentialsRequest struct {
	Type            string `json:"type"`
	Username        string `json:"username,omitempty"`
	Password        string `json:"password,omitempty"`
	APIKey          string `json:"api_key,omitempty"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	Region          string `json:"region,omitempty"`
	Service         string `json:"service,omitempty"`
}

func (c LogReceiverCredentialsRequest) String() string {
	return "{Type:" + c.Type + " [redacted]}"
}

func (c LogReceiverCredentialsRequest) GoString() string {
	return "lyngbak.LogReceiverCredentialsRequest" + c.String()
}

type CreateLogReceiverRequest struct {
	Name          string                         `json:"name"`
	Kind          string                         `json:"kind,omitempty"`
	Enabled       *bool                          `json:"enabled,omitempty"`
	DefaultOn     *bool                          `json:"default_on,omitempty"`
	Sources       []string                       `json:"sources,omitempty"`
	Endpoint      string                         `json:"endpoint,omitempty"`
	TargetAppUUID string                         `json:"target_app_uuid,omitempty"`
	TargetPort    int                            `json:"target_port,omitempty"`
	TargetScheme  string                         `json:"target_scheme,omitempty"`
	Settings      *LogReceiverSettingsRequest    `json:"settings,omitempty"`
	Credentials   *LogReceiverCredentialsRequest `json:"credentials,omitempty"`
	CACertificate string                         `json:"ca_certificate,omitempty"`
	TLSServerName string                         `json:"tls_server_name,omitempty"`
}

type UpdateLogReceiverRequest struct {
	Name          *string                        `json:"name,omitempty"`
	Enabled       *bool                          `json:"enabled,omitempty"`
	DefaultOn     *bool                          `json:"default_on,omitempty"`
	Sources       *[]string                      `json:"sources,omitempty"`
	Endpoint      *string                        `json:"endpoint,omitempty"`
	TargetAppUUID *string                        `json:"target_app_uuid,omitempty"`
	TargetPort    *int                           `json:"target_port,omitempty"`
	TargetScheme  *string                        `json:"target_scheme,omitempty"`
	Settings      *LogReceiverSettingsRequest    `json:"settings,omitempty"`
	Credentials   *LogReceiverCredentialsRequest `json:"credentials,omitempty"`
	CACertificate *string                        `json:"ca_certificate,omitempty"`
	TLSServerName *string                        `json:"tls_server_name,omitempty"`
}

const LogStorageColumn = "log_storage"

type LogRouting struct {
	Receivers  []LogRoutingReceiver `json:"receivers"`
	Rows       []LogRoutingRow      `json:"rows"`
	Pagination LogRoutingPagination `json:"pagination"`
}

type LogRoutingReceiver struct {
	UUID    string `json:"uuid"`
	Name    string `json:"name"`
	Enabled *bool  `json:"enabled"`
}

type LogRoutingRow struct {
	Level       string                    `json:"level"`
	UUID        string                    `json:"uuid"`
	Name        string                    `json:"name"`
	ProjectUUID *string                   `json:"project_uuid"`
	ParentUUID  *string                   `json:"parent_uuid"`
	Free        bool                      `json:"free"`
	Cells       map[string]LogRoutingCell `json:"cells"`
}

type LogRoutingCell struct {
	Set       *string           `json:"set"`
	Result    string            `json:"result"`
	From      *LogRoutingSource `json:"from"`
	Automatic bool              `json:"automatic"`
	Reason    *string           `json:"reason"`
}

type LogRoutingSource struct {
	Level string `json:"level"`
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
}

type LogRoutingPagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type LogRoutingOptions struct {
	ProjectUUID  string
	ReceiverUUID string
	Page         int
	Limit        int
}

type LogRoutingSetting struct {
	Level  string `json:"level"`
	UUID   string `json:"uuid"`
	Column string `json:"column"`
	Value  string `json:"value"`
}

type UpdateLogRoutingRequest struct {
	Cells []LogRoutingSetting `json:"cells"`
}

type LogRoutingChange struct {
	Cells []LogRoutingSetting `json:"cells"`
}
