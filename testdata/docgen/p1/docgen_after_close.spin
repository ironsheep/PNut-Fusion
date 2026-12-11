'' code after a comment's close

CON
  {Spin2_Doc_CON}
  { a comment
  that ends here } AFTER_CLOSE = 9   ' a constant after the close
  {{ a doc comment
  that ends here }} AFTER_DOC = 10   ' a constant after a doc comment
  { nested { comment }
  ends here } AFTER_NESTED = 11      ' a constant after a nested comment

PUB shown
'' a method
