main() {
    extrn printf;
    extrn f,g,h; auto b,i,x;
    g[0]=h; b=0; i=0; x=2; printf("%d ",(b?f:g[i])(1,x>1)); b=1;
    printf("%d",(b?f:g[i])(1,x>1));
}
f(a,b) return(a+b);
h(a,b) return(10*a+b);
g[1];
