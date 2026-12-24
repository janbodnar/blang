main() {

        auto a,b,c,d;
        a=getvec(1); b=getvec(2); c=getvec(0);
        a[0]=9; b[2]=8;
        rlsevec(a,1); rlsevec(b,2);
        d=getvec(4);
        printf("%d %d %d",d==a,d[0],d[4]);
        rlsevec(c,0); rlsevec(d,4);
        printf(" %d",getvec(5)==a);

}
