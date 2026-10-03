package models

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/authress/authress-sdk.go/utilities"
)

// checks if the ApplicationCollection type satisfies the MappedNullable interface at compile time
var _ utilities.MappedNullable = &ApplicationCollection{}

// ApplicationCollection A collection of applications
type ApplicationCollection struct {
	// A list of applications
	Applications []Application `json:"applications"`
	Pagination   *Pagination   `json:"pagination,omitempty"`
}

type _ApplicationCollection ApplicationCollection

// NewApplicationCollection instantiates a new ApplicationCollection object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewApplicationCollection(applications []Application) *ApplicationCollection {
	this := ApplicationCollection{}
	this.Applications = applications
	return &this
}

// NewApplicationCollectionWithDefaults instantiates a new ApplicationCollection object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewApplicationCollectionWithDefaults() *ApplicationCollection {
	this := ApplicationCollection{}
	return &this
}

// GetApplications returns the Applications field value
func (o *ApplicationCollection) GetApplications() []Application {
	if o == nil {
		var ret []Application
		return ret
	}

	return o.Applications
}

// GetApplicationsOk returns a tuple with the Applications field value
// and a boolean to check if the value has been set.
func (o *ApplicationCollection) GetApplicationsOk() ([]Application, bool) {
	if o == nil {
		return nil, false
	}
	return o.Applications, true
}

// SetApplications sets field value
func (o *ApplicationCollection) SetApplications(v []Application) {
	o.Applications = v
}

// GetPagination returns the Pagination field value if set, zero value otherwise.
func (o *ApplicationCollection) GetPagination() Pagination {
	if o == nil || utilities.IsNil(o.Pagination) {
		var ret Pagination
		return ret
	}
	return *o.Pagination
}

// GetPaginationOk returns a tuple with the Pagination field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationCollection) GetPaginationOk() (*Pagination, bool) {
	if o == nil || utilities.IsNil(o.Pagination) {
		return nil, false
	}
	return o.Pagination, true
}

// HasPagination returns a boolean if a field has been set.
func (o *ApplicationCollection) HasPagination() bool {
	if o != nil && !utilities.IsNil(o.Pagination) {
		return true
	}

	return false
}

// SetPagination gets a reference to the given Pagination and assigns it to the Pagination field.
func (o *ApplicationCollection) SetPagination(v Pagination) {
	o.Pagination = &v
}

func (o ApplicationCollection) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ApplicationCollection) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["applications"] = o.Applications
	if !utilities.IsNil(o.Pagination) {
		toSerialize["pagination"] = o.Pagination
	}
	return toSerialize, nil
}

func (o *ApplicationCollection) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"applications",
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

	varApplicationCollection := _ApplicationCollection{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varApplicationCollection)

	if err != nil {
		return err
	}

	*o = ApplicationCollection(varApplicationCollection)

	return err
}

type NullableApplicationCollection struct {
	value *ApplicationCollection
	isSet bool
}

func (v NullableApplicationCollection) Get() *ApplicationCollection {
	return v.value
}

func (v *NullableApplicationCollection) Set(val *ApplicationCollection) {
	v.value = val
	v.isSet = true
}

func (v NullableApplicationCollection) IsSet() bool {
	return v.isSet
}

func (v *NullableApplicationCollection) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableApplicationCollection(val *ApplicationCollection) *NullableApplicationCollection {
	return &NullableApplicationCollection{value: val, isSet: true}
}

func (v NullableApplicationCollection) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableApplicationCollection) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}
