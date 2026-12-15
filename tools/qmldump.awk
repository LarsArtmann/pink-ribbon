/^    Component \{/ { s = 0 }
$0 ~ "name: \"" T "\"" { s = 1 }
s { print }
