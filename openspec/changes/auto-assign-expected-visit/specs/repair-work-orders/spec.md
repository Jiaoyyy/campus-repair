# Delta Spec: Repair Work Orders

## Auto-assign on dispatch

- **GIVEN** an admin dispatches an unassigned work order to a matching technician
- **THEN** the order SHALL transition directly to `in_progress` and the technician SHALL be the assignee without any accept step.
- **WHEN** an order is in `in_progress` and an admin reassigns it to another technician
- **THEN** the order SHALL remain in `in_progress`, the new assignee SHALL see the order, the previous assignee SHALL lose detail access, and the reassignment reason SHALL be recorded.
- **WHEN** an order is in legacy `assigned` status
- **THEN** the existing accept and reassign transitions SHALL remain valid for that order.

## Expected visit time

- **WHEN** the assigned technician of an `in_progress` order sets, modifies or clears `expected_visit_at`
- **THEN** the change SHALL be persisted, versioned, and audited with `work_order.expected_visit`.
- **GIVEN** `expected_visit_at` is set on an order
- **THEN** the requester and admin SHALL see the expected visit time in the order detail; when unset, the detail SHALL show a pending-arrangement label.
- **WHEN** a user who is not the assigned technician, or a requester/admin, attempts to modify `expected_visit_at`
- **THEN** the server SHALL reject the request.

## Earliest availability

- **WHEN** an admin lists candidate technicians for a category
- **THEN** each candidate SHALL include `earliest_available`: the maximum of the technician's open-order expected visit times and unfinished visit end times.
- **WHEN** the assistant lists dispatch candidates or a worklist recommendation
- **THEN** candidates SHALL include `earliest_available` and display it as the earliest schedulable slot.
