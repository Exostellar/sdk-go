package types

import (
	"fmt"
	"time"
)

type DeviceVariable struct {
	NeedUpdate bool
	Id         int       `json:"id,omitempty"`
	Name       string    `json:"name,omitempty"`
	Value      string    `json:"value,omitempty"`
	Variable   string    `json:"variable,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	DeviceId   int64     `json:"device_id,omitempty"`
}

type VariablesManager struct {
	Variables []DeviceVariable `json:"variables,omitempty"`
}

func (vm *VariablesManager) GetVariable(name string) (DeviceVariable, error) {
	for _, v := range vm.Variables {
		if v.Name == name {
			return v, nil
		}
	}
	return DeviceVariable{}, fmt.Errorf("device variable with name %s not found", name)
}

func (vm *VariablesManager) GetVariableValue(name string) (string, error) {
	for _, v := range vm.Variables {
		if v.Name == name {
			return v.Value, nil
		}
	}
	return "", fmt.Errorf("device variable with name %s not found", name)
}

func (vm *VariablesManager) GetVariablesForSending() map[string]string {
	res := map[string]string{}
	for _, v := range vm.Variables {
		res[v.Name] = v.Value
	}
	return res
}

func (vm *VariablesManager) AddDeviceVariable(variable DeviceVariable) error {
	if variable.Name == "" {
		return fmt.Errorf("variable name cannot be empty")
	}
	for i, v := range vm.Variables {
		if v.Name == variable.Name {
			vm.Variables[i] = variable
			return nil
		}
	}
	vm.Variables = append(vm.Variables, variable)
	return nil

}

func (vm *VariablesManager) UpdateVariables(variables []DeviceVariable) {
	vm.Variables = variables
}
