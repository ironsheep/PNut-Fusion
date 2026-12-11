'' block comment probe

CON
  {Spin2_Doc_CON}
  BRACE_CHAR = "{"              ' a brace in a string
  AFTER_BRACE = 5               ' must be listed

{ outer { inner } still in the outer comment
PUB nested_hidden
}

{{ doc block { with a brace } still doc
PUB doc_hidden
}}

PUB shown_one
'' first real method

  {
PUB indented_hidden
  }

PUB shown_two ' { a brace in a line comment
'' second real method
