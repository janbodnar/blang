main() {
    auto x,p;
    x=7; p= &x;
    printf("%d %d", (&*(p|262144))==p, *(p|262144));
}
