main() {
    extrn putchar;
    auto a,b;
    if ((a=1)&(b=2)) putchar('A');
    if ((a=0)|(b=3)) putchar('O');
    putchar(a+'0'); putchar(b+'0');
    if ((a=1)|(b=4)) putchar(b+'0');
}
