property prop_alias_no_spaces
  forall s: Utf8
  invariant farisite_spec_prop_alias(s) == true
  max_cases 16
  shrink_max_steps 8
end

scenario farivalidate_core_checks
  entry farisite_valid_id
  seed 42
  event at 0ms input "default"
  assert id_ok farisite_valid_id("default") == true "default guide id valid"
  assert suite_ok farisite_spec_check_all() == true "core farisite validation checks pass"
end
