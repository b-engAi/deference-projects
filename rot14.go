// Empty file
package piscine
func Rot14(s string) string {
  rs:=""
  for _, r:=range s{
    if( r>='a'&&r<='z')  {
      r=(r-'a'+14)%26+'a'
     }
  if ( r>='A'&&r<='Z') {
    r=(r-'A'+14)%26+'A'
      
  }
    rs+=string(r)
  }

    
  return rs

}