sum(a) {
    auto p,x;
    p= &a;
    x= *p;
    p++;
    x=+ *p;
    p++;
    return(x+*p);
}

main() {
    extrn sum,printf;
    printf("%d",sum(1,2,3));
}
