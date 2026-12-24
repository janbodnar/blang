main() {
    auto x;
    if (1&2) putchar('T');
    if ((1&2)!=0) putchar('X'); else putchar('F');
    if (0 & (x=2)) putchar('X');
    putchar(x+'0');
    if (1 & (x=3)) putchar(x+'0');
}
