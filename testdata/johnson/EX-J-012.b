main() {
    extrn n; auto i;
    i = 10;
    while( i-- ) f();
    printf("%d ",n);
    printf("%d",i);
}
n;
f() { extrn n; n++; }
