main() { extrn f,putchar; putchar('M'); 1+f(); putchar('X'); }
f() { extrn exit,putchar; putchar('F'); exit(); putchar('Y'); }
