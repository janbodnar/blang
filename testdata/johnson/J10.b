f(x) return(x+1);
main() { extrn f; auto v[0]; v[0]=f; printf("%d",v[0](8)); }
