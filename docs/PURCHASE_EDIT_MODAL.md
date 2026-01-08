# Purchase Edit Modal Feature

## Overview
Added a modal dialog for editing purchase properties in the TUI when viewing the Purchases screen.

## Usage
1. Navigate to the Purchases screen (Tab key)
2. Select a purchase using j/k navigation
3. Press `e` to open the edit modal
4. Use Tab/↓ and Shift+Tab/↑ to navigate between fields
5. Edit the following properties:
   - **Label**: Purchase name/description
   - **Cost**: Purchase cost (float value)
   - **Priority**: Purchase priority (integer)
6. Press Enter to save and re-simulate
7. Press Esc to cancel without saving

## Implementation Details

### New Files
- `cmd/yamlang-tui/components/modal.go` - Purchase modal component with:
  - Multi-field text input support (label, cost, priority)
  - Field navigation (Tab/Shift+Tab, ↑/↓)
  - Validation for all fields
  - Centered modal rendering with border

- `cmd/yamlang-tui/components/modal_test.go` - Comprehensive tests for:
  - Modal initialization
  - Field validation (empty, invalid, negative values)
  - Value extraction

### Modified Files
- `cmd/yamlang-tui/model.go` - Added modal state:
  - `purchaseModalOpen bool` - Modal visibility flag
  - `purchaseModal PurchaseModalModel` - Modal component instance

- `cmd/yamlang-tui/messages.go` - Added purchase edit message type:
  - `PurchaseEditedMsg` - Message for purchase edits (future use)

- `cmd/yamlang-tui/update.go` - Modal event handling:
  - Check for modal state before other handlers (priority)
  - Open modal on `e` key in purchases screen
  - `updatePurchaseModal()` - Handles modal interactions
  - Window size updates propagate to modal

- `cmd/yamlang-tui/view.go` - Modal rendering:
  - `renderPurchaseModal()` - Renders modal overlay with dimmed background
  - Updated footer hints to show "e: edit" option

- `cmd/yamlang-tui/screens/purchases.go` - Purchase selection:
  - `GetSelectedPurchase()` - Returns currently selected purchase

## Validation Rules
- **Label**: Cannot be empty
- **Cost**: Must be a positive number (> 0)
- **Priority**: Must be a non-negative integer (≥ 0)

## Known Limitations
1. **Config Persistence**: Currently updates in-memory projection data only. Changes are not persisted back to the YAML config file. This requires implementing YAML tree navigation and updating.

2. **Limited Fields**: Only edits label, cost, and priority. Other purchase properties (ID, payment method, installments, schedules) are not editable through the modal.

3. **No Undo**: Once saved, changes trigger immediate re-simulation. No undo functionality.

## Future Enhancements
- Persist changes back to YAML config file
- Add more editable fields (payment method, installments, etc.)
- Add confirmation dialog for destructive changes
- Implement undo/redo functionality
- Allow creating new purchases through modal
- Allow deleting purchases

## Testing
All component tests pass:
```bash
go test ./cmd/yamlang-tui/components -v
```

Tests cover:
- Modal initialization with purchase data
- Field validation (7 test cases)
- Value extraction and type conversion
