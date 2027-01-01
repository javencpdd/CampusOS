(module
  (memory (export "memory") 4 4)

  (func $done (result i32)
    (i32.store8 (i32.const 0) (i32.const 0))
    (i32.const 1))

  ;; Compare a new 16-byte post id with the compacted output prefix.
  (func $known (param $item i32) (param $end i32) (result i32)
    (local $at i32)
    (local.set $at (i32.const 3))
    (block $new
      (loop $scan
        (br_if $new (i32.ge_u (local.get $at) (local.get $end)))
        (if (i32.and
              (i64.eq (i64.load (local.get $item)) (i64.load (local.get $at)))
              (i64.eq (i64.load offset=8 (local.get $item)) (i64.load offset=8 (local.get $at))))
          (then (return (i32.const 1))))
        (local.set $at (i32.add (local.get $at) (i32.const 16)))
        (br $scan)))
    (i32.const 0))

  (func (export "campusos_step") (param $size i32) (result i32)
    (local $op i32) (local $n i32) (local $in i32) (local $out i32) (local $next i32)
    (local.set $op (i32.load8_u (i32.const 0)))
    ;; Installation challenge. No capability is requested.
    (if (i32.eq (local.get $op) (i32.const 254)) (then (return (call $done))))
    ;; Request the host's current board, tag and optional keyword.
    (if (i32.eq (local.get $op) (i32.const 16))
      (then
        (i32.store8 (i32.const 0) (i32.const 1))
        (return (i32.const 1))))
    (if (i32.ne (local.get $op) (i32.const 17)) (then unreachable))
    (if (i32.lt_u (local.get $size) (i32.const 3)) (then unreachable))
    (local.set $n (i32.load16_u (i32.const 1)))
    (if (i32.gt_u (local.get $n) (i32.const 15)) (then unreachable))
    (if (i32.eqz (local.get $n)) (then (return (call $done))))
    (local.set $in (i32.const 3))
    (local.set $out (i32.const 3))
    (loop $rows
      (if (i32.gt_u (i32.add (local.get $in) (i32.const 26)) (local.get $size)) (then unreachable))
      (local.set $next (i32.add (i32.add (local.get $in) (i32.const 26)) (i32.load16_u offset=24 (local.get $in))))
      (if (i32.gt_u (local.get $next) (local.get $size)) (then unreachable))
      (if (i32.eqz (call $known (local.get $in) (local.get $out)))
        (then
          (memory.copy (local.get $out) (local.get $in) (i32.const 16))
          (local.set $out (i32.add (local.get $out) (i32.const 16)))))
      (local.set $in (local.get $next))
      (local.set $n (i32.sub (local.get $n) (i32.const 1)))
      (br_if $rows (local.get $n)))
    (if (i32.ne (local.get $in) (local.get $size)) (then unreachable))
    ;; Only the host can approve storing these references.
    (i32.store8 (i32.const 0) (i32.const 2))
    (i32.store16 (i32.const 1) (i32.shr_u (i32.sub (local.get $out) (i32.const 3)) (i32.const 4)))
    (local.get $out)))
