# Implementation Plan

- [x] 1. Set up testing infrastructure and validation utilities
  - Install gopter property-based testing library
  - Create test file structure (main_test.go, projection_test.go, properties_test.go)
  - Implement address validation function for empty/whitespace checking
  - _Requirements: 1.4_

- [ ]* 1.1 Write property test for address validation
  - **Property 3: Empty address validation**
  - **Validates: Requirements 1.4**

- [x] 2. Enhance geocoding service with proper error handling
  - Refactor geocode function to return descriptive errors including failed address
  - Add User-Agent header validation
  - Ensure first result selection is explicit
  - _Requirements: 2.1, 2.3, 2.5, 8.1_

- [ ]* 2.1 Write property test for User-Agent header inclusion
  - **Property 4: Nominatim requests include User-Agent header**
  - **Validates: Requirements 2.1**

- [ ]* 2.2 Write property test for first result selection
  - **Property 5: First geocoding result is selected**
  - **Validates: Requirements 2.5**

- [ ]* 2.3 Write property test for geocoding error messages
  - **Property 6: Failed geocoding produces descriptive error**
  - **Validates: Requirements 2.3, 8.1**

- [x] 3. Enhance routing service with parameter validation
  - Refactor getRoute to validate URL construction includes correct parameters
  - Add explicit checks for "driving", "overview=full", "geometries=geojson"
  - Improve error messages for routing failures
  - _Requirements: 3.1, 3.2, 8.2_

- [ ]* 3.1 Write property test for OSRM URL parameters
  - **Property 7: OSRM requests use correct parameters**
  - **Validates: Requirements 3.1, 3.2**

- [ ]* 3.2 Write property test for GeoJSON parsing
  - **Property 8: GeoJSON coordinate parsing round-trip**
  - **Validates: Requirements 3.3**

- [x] 4. Improve coordinate projection with bounds checking
  - Extract projection logic into separate testable functions
  - Add explicit bounds validation before grid writes
  - Implement padding enforcement in projection
  - Handle edge cases: zero-dimension viewport, empty routes, division by zero
  - _Requirements: 5.1, 5.2, 5.3, 5.5, 9.1, 9.2, 9.4, 9.5_

- [ ]* 4.1 Write property test for bounding box calculation
  - **Property 11: Bounding box contains all route points**
  - **Validates: Requirements 5.1**

- [ ]* 4.2 Write property test for coordinate normalization
  - **Property 12: Coordinate normalization bounds**
  - **Validates: Requirements 5.2**

- [ ]* 4.3 Write property test for padding enforcement
  - **Property 13: Padding prevents edge collision**
  - **Validates: Requirements 5.3**

- [ ]* 4.4 Write property test for Y-axis inversion
  - **Property 15: Y-axis inversion for latitude**
  - **Validates: Requirements 5.5**

- [ ]* 4.5 Write property test for out-of-bounds safety
  - **Property 20: Out-of-bounds coordinates are skipped safely**
  - **Validates: Requirements 9.2, 9.5**

- [ ]* 4.6 Write unit tests for edge cases
  - Test zero-dimension viewport handling
  - Test empty route handling
  - Test division by zero in bounding box
  - _Requirements: 9.1, 9.3, 9.4_

- [x] 5. Enhance rendering with TRON styling validation
  - Ensure route points use cyan color (#00F0FF)
  - Ensure origin marker uses green (#00FF00) with circle symbol (◉)
  - Ensure destination marker uses red-pink (#FF0055) with X symbol
  - Validate background grid pattern (dots every 2 rows, 4 columns)
  - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_

- [ ]* 5.1 Write property test for route styling
  - **Property 9: Route visualization uses correct TRON styling**
  - **Validates: Requirements 4.2, 4.3, 4.4**

- [ ]* 5.2 Write property test for background grid pattern
  - **Property 10: Background grid pattern consistency**
  - **Validates: Requirements 4.5**

- [x] 6. Improve HUD rendering and positioning
  - Ensure HUD displays origin and destination in cyan
  - Ensure quit instructions display in gray
  - Validate HUD appears before map content in output
  - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5_

- [ ]* 6.1 Write property test for HUD content
  - **Property 16: HUD displays complete navigation context**
  - **Validates: Requirements 6.1, 6.2, 6.3**

- [ ]* 6.2 Write property test for HUD positioning
  - **Property 17: HUD positioned before map content**
  - **Validates: Requirements 6.4**

- [x] 7. Enhance model state management
  - Ensure Update handles WindowSizeMsg correctly
  - Ensure Update handles errMsg correctly (sets loading=false, stores error)
  - Validate Init returns fetchRouteCmd
  - Ensure all message types are handled without panicking
  - _Requirements: 5.4, 8.4, 10.2, 10.3_

- [ ]* 7.1 Write property test for window resize handling
  - **Property 14: Window resize updates dimensions**
  - **Validates: Requirements 5.4**

- [ ]* 7.2 Write property test for error state management
  - **Property 19: Error state management**
  - **Validates: Requirements 8.4**

- [ ]* 7.3 Write property test for Init command
  - **Property 21: Init command triggers route fetching**
  - **Validates: Requirements 10.2**

- [ ]* 7.4 Write property test for message handling
  - **Property 22: Update processes all message types**
  - **Validates: Requirements 10.3**

- [x] 8. Implement keyboard input handling
  - Ensure 'q' key triggers tea.Quit
  - Ensure 'ctrl+c' triggers tea.Quit
  - _Requirements: 7.1, 7.2_

- [ ]* 8.1 Write property test for quit key handling
  - **Property 18: Quit keys trigger termination**
  - **Validates: Requirements 7.1, 7.2**

- [x] 9. Add loading state visualization
  - Ensure View displays loading message when loading=true
  - Ensure loading message includes origin and destination addresses
  - _Requirements: 1.3_

- [ ]* 9.1 Write property test for loading state display
  - **Property 2: Loading state displays appropriate message**
  - **Validates: Requirements 1.3**

- [x] 10. Improve command-line argument handling
  - Ensure arguments are correctly parsed and stored in model
  - Add validation for argument count
  - Maintain default address fallback behavior
  - _Requirements: 1.1, 1.2_

- [ ]* 10.1 Write property test for argument parsing
  - **Property 1: Command-line argument parsing preserves addresses**
  - **Validates: Requirements 1.1**

- [ ]* 10.2 Write unit test for default addresses
  - Test that zero arguments uses default addresses
  - _Requirements: 1.2_

- [ ] 11. Final checkpoint - Ensure all tests pass
  - Run all unit tests and property testsNo routes matched location "/md/appointment/cmil5nj6u00045j4y5llica1b" <anonymous code>:1:147461
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/auth/me me
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/patients patients
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/appointments appointments
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/appointments/cmil5nj6u00045j4y5llica1b/chat chat
Chat carregado do backend: 1 mensagens index-D0PwYpr5.js:87:22550
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/chat/symptom-questions symptom-questions
Error getting symptom questions: 
Object { message: "Request failed with status code 500", name: "AxiosError", code: "ERR_BAD_RESPONSE", config: {…}, request: XMLHttpRequest, response: {…}, status: 500, stack: "", … }
<anonymous code>:1:147461
Source map error: Error: JSON.parse: unexpected character at line 1 column 1 of the JSON data
Stack in the worker:parseSourceMapInput@resource://devtools/client/shared/vendor/source-map/lib/util.js:163:15
_factory@resource://devtools/client/shared/vendor/source-map/lib/source-map-consumer.js:1069:22
SourceMapConsumer@resource://devtools/client/shared/vendor/source-map/lib/source-map-consumer.js:26:12No routes matched location "/md/appointment/cmil5nj6u00045j4y5llica1b" <anonymous code>:1:147461
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/auth/me me
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/patients patients
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/appointments appointments
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/appointments/cmil5nj6u00045j4y5llica1b/chat chat
Chat carregado do backend: 1 mensagens index-D0PwYpr5.js:87:22550
Referrer Policy: Ignoring the less restricted referrer policy “no-referrer-when-downgrade” for the cross-site request: https://pazinti-backend-cmocan62pq-uc.a.run.app/api/chat/symptom-questions symptom-questions
Error getting symptom questions: 
Object { message: "Request failed with status code 500", name: "AxiosError", code: "ERR_BAD_RESPONSE", config: {…}, request: XMLHttpRequest, response: {…}, status: 500, stack: "", … }
<anonymous code>:1:147461
Source map error: Error: JSON.parse: unexpected character at line 1 column 1 of the JSON data
Stack in the worker:parseSourceMapInput@resource://devtools/client/shared/vendor/source-map/lib/util.js:163:15
_factory@resource://devtools/client/shared/vendor/source-map/lib/source-map-consumer.js:1069:22
SourceMapConsumer@resource://devtools/client/shared/vendor/source-map/lib/source-map-consumer.js:26:12
_fetch@resource://devtools/client/shared/source-map-loader/utils/fetchSourceMap.js:83:19

Resource URL: https://pazinti-frontend-cmocan62pq-uc.a.run.app/md/appointment/%3Canonymous%20code%3E
Source Map URL: installHook.js.map

_fetch@resource://devtools/client/shared/source-map-loader/utils/fetchSourceMap.js:83:19

Resource URL: https://pazinti-frontend-cmocan62pq-uc.a.run.app/md/appointment/%3Canonymous%20code%3E
Source Map URL: installHook.js.map

  - Verify test coverage meets requirements
  - Ensure all tests pass, ask the user if questions arise
