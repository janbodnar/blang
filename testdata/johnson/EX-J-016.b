main() {
    printf("%d %d %d", f('a'),f('b'),f('x'));
}
f(x) { auto y,z;
switch(x) {
case 'a':
   y = 1 ;
case 'b':
   z = 2;
   }
return(10*y+z);
}
