package lyngbak

import (
	"encoding/json"
	"log/slog"
	"time"
)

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

func (c LogReceiverCredentialsRequest) LogValue() slog.Value {
	return slog.StringValue(c.String())
}

func (c *LogReceiverCredentialsRequest) forLog() *LogReceiverCredentialsRequest {
	if c == nil {
		return nil
	}
	return &LogReceiverCredentialsRequest{Type: c.Type}
}

type CreateLogReceiverRequest struct {
	Name          string                         `json:"name"`
	Kind          string                         `json:"kind,omitempty"`
	Enabled       *bool                          `json:"enabled,omitempty"`
	DefaultOn     *bool                          `json:"default_on,omitempty"`
	Sources       *[]string                      `json:"sources,omitempty"`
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

func (r CreateLogReceiverRequest) LogValue() slog.Value {
	type plain CreateLogReceiverRequest
	r.Credentials = r.Credentials.forLog()
	return slog.AnyValue(plain(r))
}

func (r UpdateLogReceiverRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateLogReceiverRequest
	return json.Marshal(struct {
		plain
		Endpoint      json.RawMessage `json:"endpoint,omitempty"`
		TargetAppUUID json.RawMessage `json:"target_app_uuid,omitempty"`
		TargetPort    json.RawMessage `json:"target_port,omitempty"`
		TargetScheme  json.RawMessage `json:"target_scheme,omitempty"`
		CACertificate json.RawMessage `json:"ca_certificate,omitempty"`
		TLSServerName json.RawMessage `json:"tls_server_name,omitempty"`
	}{
		plain:         plain(r),
		Endpoint:      nullIfZero(r.Endpoint),
		TargetAppUUID: nullIfZero(r.TargetAppUUID),
		TargetPort:    nullIfZero(r.TargetPort),
		TargetScheme:  nullIfZero(r.TargetScheme),
		CACertificate: nullIfZero(r.CACertificate),
		TLSServerName: nullIfZero(r.TLSServerName),
	})
}

func (r UpdateLogReceiverRequest) LogValue() slog.Value {
	type plain UpdateLogReceiverRequest
	r.Credentials = r.Credentials.forLog()
	return slog.AnyValue(plain(r))
}

func nullIfZero[T comparable](v *T) json.RawMessage {
	if v == nil {
		return nil
	}
	var zero T
	if *v == zero {
		return json.RawMessage("null")
	}
	data, _ := json.Marshal(*v)
	return data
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

type LogRoutingRefusal struct {
	LogRoutingSetting
	Error string `json:"error"`
}

type LogRoutingChange struct {
	Cells []LogRoutingSetting `json:"cells"`
}
