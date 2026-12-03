package core

import (
	"fmt"
	"goto/src/gpath"
	"goto/src/utils"
	"strconv"
)

type UpdateModeSpec struct {
	Long        string
	Short       string
	SourceField string
	TargetField string
	Description string
}

var UpdateModes = []UpdateModeSpec{
	{Long: "path-path", Short: "pp", SourceField: "path", TargetField: "path", Description: "Update a Path with a new Path"},
	{Long: "path-abbv", Short: "pa", SourceField: "path", TargetField: "abbv", Description: "Update a Path with a new Abbreviation"},
	{Long: "path-indx", Short: "pi", SourceField: "path", TargetField: "indx", Description: "Update a Path with a new Index"},
	{Long: "abbv-path", Short: "ap", SourceField: "abbv", TargetField: "path", Description: "Update an Abbreviation with a new Path"},
	{Long: "abbv-abbv", Short: "aa", SourceField: "abbv", TargetField: "abbv", Description: "Update an Abbreviation with a new Abbreviation"},
	{Long: "abbv-indx", Short: "ai", SourceField: "abbv", TargetField: "indx", Description: "Update an Abbreviation with a new Index"},
	{Long: "indx-path", Short: "ip", SourceField: "indx", TargetField: "path", Description: "Update an Index with a new Path"},
	{Long: "indx-abbv", Short: "ia", SourceField: "indx", TargetField: "abbv", Description: "Update an Index with a new Abbreviation"},
	{Long: "indx-indx", Short: "ii", SourceField: "indx", TargetField: "indx", Description: "Update an Index with a new Index"},
}

func parseUpdateMode(mode string) (UpdateModeSpec, bool) {
	for _, spec := range UpdateModes {
		if mode == spec.Long || mode == spec.Short {
			return spec, true
		}
	}
	return UpdateModeSpec{}, false
}

func resolveUpdateTarget(gpaths []gpath.GotoPath, sourceField, pathArg, abbvArg string, indexArg int) (int, error) {
	switch sourceField {
	case "path":
		idx, _, err := findPath(gpaths, pathArg, "")
		return idx, err
	case "abbv":
		idx, _, err := findPath(gpaths, "", abbvArg)
		return idx, err
	case "indx":
		if err := gpath.IsValidIndex(len(gpaths), strconv.Itoa(indexArg)); err != nil {
			return -1, err
		}
		return indexArg, nil
	default:
		return -1, fmt.Errorf("invalid source field %q", sourceField)
	}
}

func applyUpdateField(gpaths []gpath.GotoPath, idx int, targetField, newValue string) error {
	switch targetField {
	case "path":
		if err := gpath.ValidPathVar(&newValue); err != nil {
			return err
		}
		gpaths[idx].Path = newValue
		return nil
	case "abbv":
		if err := gpath.ValidAbbreviationVar(&newValue); err != nil {
			return err
		}
		gpaths[idx].Abbreviation = newValue
		return nil
	case "indx":
		if err := gpath.IsValidIndex(len(gpaths), newValue); err != nil {
			return err
		}
		targetIdx, _ := strconv.Atoi(newValue)
		gpaths[idx], gpaths[targetIdx] = gpaths[targetIdx], gpaths[idx]
		return nil
	default:
		return fmt.Errorf("invalid target field %q", targetField)
	}
}

func UpdatePath(mode string, pathArg, abbvArg string, indexArg int, newValue string, useTemporal bool) error {
	spec, ok := parseUpdateMode(mode)
	if !ok {
		return fmt.Errorf("invalid values of modes to update, use goto update -m show")
	}

	gpaths, err := utils.LoadGPaths(useTemporal)
	if err != nil {
		return err
	}

	idx, err := resolveUpdateTarget(gpaths, spec.SourceField, pathArg, abbvArg, indexArg)
	if err != nil {
		return err
	}

	if err := applyUpdateField(gpaths, idx, spec.TargetField, newValue); err != nil {
		return err
	}

	return utils.UpdateGPaths(useTemporal, gpaths)
}
