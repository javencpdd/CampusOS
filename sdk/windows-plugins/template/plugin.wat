(module
  (memory (export "memory") 4 4)
  ;; Request a search only on the initial user gesture (0x10).
  ;; Return Done on installation (0xfe) and after the results (0x11).
  (func (export "campusos_step") (param $length i32) (result i32)
    (i32.store8 (i32.const 0) (i32.eq (i32.load8_u (i32.const 0)) (i32.const 16)))
    (i32.const 1)))
