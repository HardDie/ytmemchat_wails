# UC-13: Edit commands.yaml from the window

**Module:** `internal/alerts` (`LoadFile` / `SaveFile`) and Wails `GetAlertCommands` / `SaveAlertCommands`  
**Status:** Implemented  
**Actors:** Operator in the Commands pane  
**Goal:** Add and edit alert commands, writing volume and scale only when set  
**Preconditions:** A `commands.yaml` path is saved in Configuration  

## Main scenario (happy path)

1. The window calls `GetAlertCommands`. A missing file yields an empty list (path is still returned).
2. The operator adds a command with `name` and `file`. The folder icon sets `file` from a file inside the Config media folder. The stored value is relative. Volume and scale may be left empty.
3. `SaveAlertCommands` writes YAML. Nil volume and scale keys are omitted. Duplicate names (case-insensitive) are rejected. Volume and scale, when set, must be non-negative with at most two decimal digits.
4. The matcher is reloaded if OBS HTTP is running (YouTube Start is not required).

## Alternative scenarios and errors

* **1a. Empty commands.yaml path:** error telling the operator to set the path in Configuration.
* **2a. Browse outside the media folder:** picker returns an error; the row is unchanged.
* **2b. Empty Name and a chosen file:** Name is set from the filename without its extension. A Name already typed is left as-is.
* **3a. Empty name or file:** save rejected; the previous file is left unchanged.
* **3b. Volume or scale has more than two decimal digits, is negative, or is not a number:** save rejected.
* **3c. Invalid YAML on load:** Get returns the decode error.
* **2c. Operator types aliases:** words split by commas or spaces become `aliases`. Blank words are dropped.
* **2d. Alias matches a name or another alias:** the Aliases field turns red. Save YAML stays off.
* **3d. Alias clash or multi-word alias reaches the backend:** save rejected.

## Postconditions

* On success the file contains only the fields the operator set (no `aliases` key when there are none). Runtime matching still defaults missing volume/scale to 1.
