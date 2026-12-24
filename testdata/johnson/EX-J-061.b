main() {
    printf("%d %d %d",check(64),check(65),check(0));
}
check(a) { if( a&077 )goto label; return(0); label: return(1); }
