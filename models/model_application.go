package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/authress/authress-sdk.go/utilities"
)

// checks if the Application type satisfies the MappedNullable interface at compile time
var _ utilities.MappedNullable = &Application{}

// Application A registered application.
type Application struct {
	// The unique ID of the application.
	ApplicationId string `json:"applicationId"`
	// The name of the application.
	Name utilities.NullableString `json:"name,omitempty"`
	// A list of allowed redirect urls for the application.
	RedirectUrls []string `json:"redirectUrls,omitempty"`
	// A list of allowed audiences for the application.
	Audiences []string `json:"audiences,omitempty"`
	// The session configuration for the application.
	SessionType utilities.NullableString `json:"sessionType,omitempty"`
	// When set to true, Authress will generate an access token for the user when logging into the application.
	EnableAccessToToken utilities.NullableBool `json:"enableAccessToToken,omitempty"`
	CreatedTime         time.Time              `json:"createdTime"`
	LastUpdated         time.Time              `json:"lastUpdated"`
	// Specifies if the application is actively being used.
	IsActiveApplication utilities.NullableBool `json:"isActiveApplication,omitempty"`
	// The tags associated with this resource, this property is an map. { key1: value1, key2: value2 }
	Tags map[string]string `json:"tags,omitempty"`
}

type _Application Application

// NewApplication instantiates a new Application object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApplication(applicationId string, createdTime time.Time, lastUpdated time.Time) *Application {
	this := Application{}
	this.ApplicationId = applicationId
	this.CreatedTime = createdTime
	this.LastUpdated = lastUpdated
	return &this
}

// NewApplicationWithDefaults instantiates a new Application object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApplicationWithDefaults() *Application {
	this := Application{}
	return &this
}

// GetApplicationId returns the ApplicationId field value
func (o *Application) GetApplicationId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ApplicationId
}

// GetApplicationIdOk returns a tuple with the ApplicationId field value
// and a boolean to check if the value has been set.
func (o *Application) GetApplicationIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ApplicationId, true
}

// SetApplicationId sets field value
func (o *Application) SetApplicationId(v string) {
	o.ApplicationId = v
}

// GetName returns the Name field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Application) GetName() string {
	if o == nil || utilities.IsNil(o.Name.Get()) {
		var ret string
		return ret
	}
	return *o.Name.Get()
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *Application) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Name.Get(), o.Name.IsSet()
}

// HasName returns a boolean if a field has been set.
func (o *Application) HasName() bool {
	if o != nil && o.Name.IsSet() {
		return true
	}

	return false
}

// SetName gets a reference to the given NullableString and assigns it to the Name field.
func (o *Application) SetName(v string) {
	o.Name.Set(&v)
}

// SetNameNil sets the value for Name to be an explicit nil
func (o *Application) SetNameNil() {
	o.Name.Set(nil)
}

// UnsetName ensures that no value is present for Name, not even an explicit nil
func (o *Application) UnsetName() {
	o.Name.Unset()
}

// GetRedirectUrls returns the RedirectUrls field value if set, zero value otherwise.
func (o *Application) GetRedirectUrls() []string {
	if o == nil || utilities.IsNil(o.RedirectUrls) {
		var ret []string
		return ret
	}
	return o.RedirectUrls
}

// GetRedirectUrlsOk returns a tuple with the RedirectUrls field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Application) GetRedirectUrlsOk() ([]string, bool) {
	if o == nil || utilities.IsNil(o.RedirectUrls) {
		return nil, false
	}
	return o.RedirectUrls, true
}

// HasRedirectUrls returns a boolean if a field has been set.
func (o *Application) HasRedirectUrls() bool {
	if o != nil && !utilities.IsNil(o.RedirectUrls) {
		return true
	}

	return false
}

// SetRedirectUrls gets a reference to the given []string and assigns it to the RedirectUrls field.
func (o *Application) SetRedirectUrls(v []string) {
	o.RedirectUrls = v
}

// GetAudiences returns the Audiences field value if set, zero value otherwise.
func (o *Application) GetAudiences() []string {
	if o == nil || utilities.IsNil(o.Audiences) {
		var ret []string
		return ret
	}
	return o.Audiences
}

// GetAudiencesOk returns a tuple with the Audiences field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Application) GetAudiencesOk() ([]string, bool) {
	if o == nil || utilities.IsNil(o.Audiences) {
		return nil, false
	}
	return o.Audiences, true
}

// HasAudiences returns a boolean if a field has been set.
func (o *Application) HasAudiences() bool {
	if o != nil && !utilities.IsNil(o.Audiences) {
		return true
	}

	return false
}

// SetAudiences gets a reference to the given []string and assigns it to the Audiences field.
func (o *Application) SetAudiences(v []string) {
	o.Audiences = v
}

// GetSessionType returns the SessionType field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Application) GetSessionType() string {
	if o == nil || utilities.IsNil(o.SessionType.Get()) {
		var ret string
		return ret
	}
	return *o.SessionType.Get()
}

// GetSessionTypeOk returns a tuple with the SessionType field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *Application) GetSessionTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SessionType.Get(), o.SessionType.IsSet()
}

// HasSessionType returns a boolean if a field has been set.
func (o *Application) HasSessionType() bool {
	if o != nil && o.SessionType.IsSet() {
		return true
	}

	return false
}

// SetSessionType gets a reference to the given NullableString and assigns it to the SessionType field.
func (o *Application) SetSessionType(v string) {
	o.SessionType.Set(&v)
}

// SetSessionTypeNil sets the value for SessionType to be an explicit nil
func (o *Application) SetSessionTypeNil() {
	o.SessionType.Set(nil)
}

// UnsetSessionType ensures that no value is present for SessionType, not even an explicit nil
func (o *Application) UnsetSessionType() {
	o.SessionType.Unset()
}

// GetEnableAccessToToken returns the EnableAccessToToken field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Application) GetEnableAccessToToken() bool {
	if o == nil || utilities.IsNil(o.EnableAccessToToken.Get()) {
		var ret bool
		return ret
	}
	return *o.EnableAccessToToken.Get()
}

// GetEnableAccessToTokenOk returns a tuple with the EnableAccessToToken field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *Application) GetEnableAccessToTokenOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.EnableAccessToToken.Get(), o.EnableAccessToToken.IsSet()
}

// HasEnableAccessToToken returns a boolean if a field has been set.
func (o *Application) HasEnableAccessToToken() bool {
	if o != nil && o.EnableAccessToToken.IsSet() {
		return true
	}

	return false
}

// SetEnableAccessToToken gets a reference to the given NullableBool and assigns it to the EnableAccessToToken field.
func (o *Application) SetEnableAccessToToken(v bool) {
	o.EnableAccessToToken.Set(&v)
}

// SetEnableAccessToTokenNil sets the value for EnableAccessToToken to be an explicit nil
func (o *Application) SetEnableAccessToTokenNil() {
	o.EnableAccessToToken.Set(nil)
}

// UnsetEnableAccessToToken ensures that no value is present for EnableAccessToToken, not even an explicit nil
func (o *Application) UnsetEnableAccessToToken() {
	o.EnableAccessToToken.Unset()
}

// GetCreatedTime returns the CreatedTime field value
func (o *Application) GetCreatedTime() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedTime
}

// GetCreatedTimeOk returns a tuple with the CreatedTime field value
// and a boolean to check if the value has been set.
func (o *Application) GetCreatedTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedTime, true
}

// SetCreatedTime sets field value
func (o *Application) SetCreatedTime(v time.Time) {
	o.CreatedTime = v
}

// GetLastUpdated returns the LastUpdated field value
func (o *Application) GetLastUpdated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value
// and a boolean to check if the value has been set.
func (o *Application) GetLastUpdatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastUpdated, true
}

// SetLastUpdated sets field value
func (o *Application) SetLastUpdated(v time.Time) {
	o.LastUpdated = v
}

// GetIsActiveApplication returns the IsActiveApplication field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Application) GetIsActiveApplication() bool {
	if o == nil || utilities.IsNil(o.IsActiveApplication.Get()) {
		var ret bool
		return ret
	}
	return *o.IsActiveApplication.Get()
}

// GetIsActiveApplicationOk returns a tuple with the IsActiveApplication field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *Application) GetIsActiveApplicationOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.IsActiveApplication.Get(), o.IsActiveApplication.IsSet()
}

// HasIsActiveApplication returns a boolean if a field has been set.
func (o *Application) HasIsActiveApplication() bool {
	if o != nil && o.IsActiveApplication.IsSet() {
		return true
	}

	return false
}

// SetIsActiveApplication gets a reference to the given NullableBool and assigns it to the IsActiveApplication field.
func (o *Application) SetIsActiveApplication(v bool) {
	o.IsActiveApplication.Set(&v)
}

// SetIsActiveApplicationNil sets the value for IsActiveApplication to be an explicit nil
func (o *Application) SetIsActiveApplicationNil() {
	o.IsActiveApplication.Set(nil)
}

// UnsetIsActiveApplication ensures that no value is present for IsActiveApplication, not even an explicit nil
func (o *Application) UnsetIsActiveApplication() {
	o.IsActiveApplication.Unset()
}

// GetTags returns the Tags field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *Application) GetTags() map[string]string {
	if o == nil {
		var ret map[string]string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned
func (o *Application) GetTagsOk() (*map[string]string, bool) {
	if o == nil || utilities.IsNil(o.Tags) {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *Application) HasTags() bool {
	if o != nil && utilities.IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given map[string]string and assigns it to the Tags field.
func (o *Application) SetTags(v map[string]string) {
	o.Tags = v
}

func (o Application) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Application) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["applicationId"] = o.ApplicationId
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
	if o.EnableAccessToToken.IsSet() {
		toSerialize["enableAccessToToken"] = o.EnableAccessToToken.Get()
	}
	toSerialize["createdTime"] = o.CreatedTime
	toSerialize["lastUpdated"] = o.LastUpdated
	if o.IsActiveApplication.IsSet() {
		toSerialize["isActiveApplication"] = o.IsActiveApplication.Get()
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	return toSerialize, nil
}

func (o *Application) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"applicationId",
		"tags",
		"redirectUrls",
		"name",
		"enableAccessToToken",
		"createdTime",
		"lastUpdated",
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

	varApplication := _Application{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varApplication)

	if err != nil {
		return err
	}

	*o = Application(varApplication)

	return err
}

type NullableApplication struct {
	value *Application
	isSet bool
}

func (v NullableApplication) Get() *Application {
	return v.value
}

func (v *NullableApplication) Set(val *Application) {
	v.value = val
	v.isSet = true
}

func (v NullableApplication) IsSet() bool {
	return v.isSet
}

func (v *NullableApplication) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApplication(val *Application) *NullableApplication {
	return &NullableApplication{value: val, isSet: true}
}

func (v NullableApplication) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApplication) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
