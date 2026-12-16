package miro

import (
	"fmt"
	"strconv"
	"strings"
)

// =============================================================================
// Connector Anchors - where each end of a connector attaches to its item
// =============================================================================

// validSnapTo lists the item sides Miro accepts for a connector end's snapTo.
var validSnapTo = map[string]bool{
	"auto": true, "top": true, "right": true, "bottom": true, "left": true,
}

// connectorEnd is one end of a connector as the caller described it: the
// item it attaches to and an optional side or relative position.
type connectorEnd struct {
	key      string // "startItem" or "endItem"
	argName  string // "start" or "end", the tool argument prefix
	itemID   string
	snapTo   string
	position *ConnectorAnchor
}

// hasAnchor reports whether the caller chose a side or a position.
func (e connectorEnd) hasAnchor() bool {
	return e.snapTo != "" || e.position != nil
}

// toBody validates the anchor and renders the endpoint object Miro expects:
// {"id", "snapTo"} or {"id", "position": {"x", "y"}}. The id is omitted when
// empty, so an update can move the anchor without changing the item.
func (e connectorEnd) toBody() (map[string]interface{}, error) {
	body := make(map[string]interface{})
	if e.itemID != "" {
		body["id"] = e.itemID
	}
	if e.snapTo != "" && e.position != nil {
		return nil, fmt.Errorf("%s_snap_to and %s_position are mutually exclusive: pass one or the other", e.argName, e.argName)
	}
	if e.snapTo != "" {
		return body, e.addSnapTo(body)
	}
	if e.position != nil {
		return body, e.addPosition(body)
	}
	return body, nil
}

// addSnapTo validates and sets the side the connector end attaches to.
func (e connectorEnd) addSnapTo(body map[string]interface{}) error {
	side := strings.ToLower(strings.TrimSpace(e.snapTo))
	if !validSnapTo[side] {
		return fmt.Errorf("%s_snap_to %q is invalid: use auto, top, right, bottom or left", e.argName, e.snapTo)
	}
	body["snapTo"] = side
	return nil
}

// addPosition validates and sets the relative attachment point.
func (e connectorEnd) addPosition(body map[string]interface{}) error {
	x, err := normalizeAnchorPercent(e.argName+"_position.x", e.position.X)
	if err != nil {
		return err
	}
	y, err := normalizeAnchorPercent(e.argName+"_position.y", e.position.Y)
	if err != nil {
		return err
	}
	body["position"] = map[string]string{"x": x, "y": y}
	return nil
}

// normalizeAnchorPercent turns "50%", "50" or "12.5 %" into Miro's
// percentage string form, rejecting empty, non-numeric and out-of-range
// values. A bare number is read as a percentage, so "50" means "50%".
func normalizeAnchorPercent(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	if trimmed == "" {
		return "", fmt.Errorf("%s is required: a percentage from 0%% to 100%%, such as \"50%%\"", field)
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return "", fmt.Errorf("%s %q is not a percentage: use a value from 0%% to 100%%, such as \"50%%\"", field, raw)
	}
	if value < 0 || value > 100 {
		return "", fmt.Errorf("%s %q is out of range: use a value from 0%% to 100%%", field, raw)
	}
	return strconv.FormatFloat(value, 'f', -1, 64) + "%", nil
}

// applyConnectorEnds adds each end that needs to be sent to the request body.
// An end with no item ID and no anchor is left out, so an update keeps it.
func applyConnectorEnds(body map[string]interface{}, ends ...connectorEnd) error {
	for _, end := range ends {
		if end.itemID == "" && !end.hasAnchor() {
			continue
		}
		endpoint, err := end.toBody()
		if err != nil {
			return err
		}
		body[end.key] = endpoint
	}
	return nil
}

// createConnectorEnds describes both ends of a connector being created.
func createConnectorEnds(args CreateConnectorArgs) []connectorEnd {
	return []connectorEnd{
		{key: "startItem", argName: "start", itemID: args.StartItemID, snapTo: args.StartSnapTo, position: args.StartPosition},
		{key: "endItem", argName: "end", itemID: args.EndItemID, snapTo: args.EndSnapTo, position: args.EndPosition},
	}
}

// updateConnectorEnds describes the anchor changes of a connector update.
func updateConnectorEnds(args UpdateConnectorArgs) []connectorEnd {
	return []connectorEnd{
		{key: "startItem", argName: "start", snapTo: args.StartSnapTo, position: args.StartPosition},
		{key: "endItem", argName: "end", snapTo: args.EndSnapTo, position: args.EndPosition},
	}
}
