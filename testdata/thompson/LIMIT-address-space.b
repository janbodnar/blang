main() {
    extrn printf;
    auto x,p;
    x=7; p= &x;
    printf("%d %d", p<0, *p);
}
