package models

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/authress/authress-sdk.go/utilities"
)

// checks if the ApplicationRequest type satisfies the MappedNullable interface at compile time
var _ utilities.MappedNullable = &ApplicationRequest{}

// ApplicationRequest The application configuration used to create or update an application.
type ApplicationRequest struct {
	// The name of the application.
	Name utilities.NullableString `json:"name,omitempty"`
	// A list of allowed redirect urls for the application.
	RedirectUrls []string `json:"redirectUrls,omitempty"`
	// A list of allowed audiences for the application.
	Audiences []string `json:"audiences,omitempty"`
	// The session configuration for the application.
	SessionType utilities.NullableString `json:"sessionType,omitempty"`
	// The tags associated with this resource, this property is an map. { key1: value1, key2: value2 }
	Tags map[string]string `json:"tags,omitempty"`
}

type _ApplicationRequest ApplicationRequest

// NewApplicationRequest instantiates a new ApplicationRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApplicationRequest(name string, redirectUrls []string) *ApplicationRequest {
	this := ApplicationRequest{}
	this.Name = *utilities.NewNullableString(&name)
	this.RedirectUrls = redirectUrls
	return &this
}

// NewApplicationRequestWithDefaults instantiates a new ApplicationRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApplicationRequestWithDefaults() *ApplicationRequest {
	this := ApplicationRequest{}
	return &this
}

// GetName returns the Name field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ApplicationRequest) GetName() string {
	if o == nil || utilities.IsNil(o.Name.Get()) {
		var ret string
		return ret
	}
	return *o.Name.Get()
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ApplicationRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Name.Get(), o.Name.IsSet()
}

// HasName returns a boolean if a field has been set.
func (o *ApplicationRequest) HasName() bool {
	if o != nil && o.Name.IsSet() {
		return true
	}

	return false
}

// SetName gets a reference to the given NullableString and assigns it to the Name field.
func (o *ApplicationRequest) SetName(v string) {
	o.Name.Set(&v)
}

// SetNameNil sets the value for Name to be an explicit nil
func (o *ApplicationRequest) SetNameNil() {
	o.Name.Set(nil)
}

// UnsetName ensures that no value is present for Name, not even an explicit nil
func (o *ApplicationRequest) UnsetName() {
	o.Name.Unset()
}

// GetRedirectUrls returns the RedirectUrls field value if set, zero value otherwise.
func (o *ApplicationRequest) GetRedirectUrls() []string {
	if o == nil || utilities.IsNil(o.RedirectUrls) {
		var ret []string
		return ret
	}
	return o.RedirectUrls
}

// GetRedirectUrlsOk returns a tuple with the RedirectUrls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationRequest) GetRedirectUrlsOk() ([]string, bool) {
	if o == nil || utilities.IsNil(o.RedirectUrls) {
		return nil, false
	}
	return o.RedirectUrls, true
}

// HasRedirectUrls returns a boolean if a field has been set.
func (o *ApplicationRequest) HasRedirectUrls() bool {
	if o != nil && !utilities.IsNil(o.RedirectUrls) {
		return true
	}

	return false
}

// SetRedirectUrls gets a reference to the given []string and assigns it to the RedirectUrls field.
func (o *ApplicationRequest) SetRedirectUrls(v []string) {
	o.RedirectUrls = v
}

// GetAudiences returns the Audiences field value if set, zero value otherwise.
func (o *ApplicationRequest) GetAudiences() []string {
	if o == nil || utilities.IsNil(o.Audiences) {
		var ret []string
		return ret
	}
	return o.Audiences
}

// GetAudiencesOk returns a tuple with the Audiences field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationRequest) GetAudiencesOk() ([]string, bool) {
	if o == nil || utilities.IsNil(o.Audiences) {
		return nil, false
	}
	return o.Audiences, true
}

// HasAudiences returns a boolean if a field has been set.
func (o *ApplicationRequest) HasAudiences() bool {
	if o != nil && !utilities.IsNil(o.Audiences) {
		return true
	}

	return false
}

// SetAudiences gets a reference to the given []string and assigns it to the Audiences field.
func (o *ApplicationRequest) SetAudiences(v []string) {
	o.Audiences = v
}

// GetSessionType returns the SessionType field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ApplicationRequest) GetSessionType() string {
	if o == nil || utilities.IsNil(o.SessionType.Get()) {
		var ret string
		return ret
	}
	return *o.SessionType.Get()
}

// GetSessionTypeOk returns a tuple with the SessionType field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ApplicationRequest) GetSessionTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SessionType.Get(), o.SessionType.IsSet()
}

// HasSessionType returns a boolean if a field has been set.
func (o *ApplicationRequest) HasSessionType() bool {
	if o != nil && o.SessionType.IsSet() {
		return true
	}

	return false
}

// SetSessionType gets a reference to the given NullableString and assigns it to the SessionType field.
func (o *ApplicationRequest) SetSessionType(v string) {
	o.SessionType.Set(&v)
}

// SetSessionTypeNil sets the value for SessionType to be an explicit nil
func (o *ApplicationRequest) SetSessionTypeNil() {
	o.SessionType.Set(nil)
}

// UnsetSessionType ensures that no value is present for SessionType, not even an explicit nil
func (o *ApplicationRequest) UnsetSessionType() {
	o.SessionType.Unset()
}

// GetTags returns the Tags field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ApplicationRequest) GetTags() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *ApplicationRequest) GetTagsOk() (*map[string]string, bool) {
	if o == nil || utilities.IsNil(o.Tags) {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ApplicationRequest) HasTags() bool {
	if o != nil && utilities.IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given map[string]string and assigns it to the Tags field.
func (o *ApplicationRequest) SetTags(v map[string]string) {
	o.Tags = v
}

func (o ApplicationRequest) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ApplicationRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if o.Name.IsSet() {
		toSerialize["name"] = o.Name.Get()
	}
	if !utilities.IsNil(o.RedirectUrls) {
		toSerialize["redirectUrls"] = o.RedirectUrls
	}
	if !utilities.IsNil(o.Audiences) {
		toSerialize["audiences"] = o.Audiences
	}
	if o.SessionType.IsSet() {
		toSerialize["sessionType"] = o.SessionType.Get()
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	return toSerialize, nil
}

func (o *ApplicationRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"name",
		"redirectUrls",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err
	}

	for _, requiredProperty := range requiredProperties {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varApplicationRequest := _ApplicationRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varApplicationRequest)

	if err != nil {
		return err
	}

	*o = ApplicationRequest(varApplicationRequest)

	return err
}

type NullableApplicationRequest struct {
	value *ApplicationRequest
	isSet bool
}

func (v NullableApplicationRequest) Get() *ApplicationRequest {
	return v.value
}

func (v *NullableApplicationRequest) Set(val *ApplicationRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableApplicationRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableApplicationRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApplicationRequest(val *ApplicationRequest) *NullableApplicationRequest {
	return &NullableApplicationRequest{value: val, isSet: true}
}

func (v NullableApplicationRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApplicationRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
