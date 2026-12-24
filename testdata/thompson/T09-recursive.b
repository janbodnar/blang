f(n) return(n ? n*f(n-1) : 1);
main() { extrn f,printf; printf("%d",f(5)); }
