module Parse where

import Day03

import qualified Data.Map as Map
import qualified Text.Parsec as P
import Text.Parsec.String (Parser)

caseP :: Parser Case
caseP = P.choice
  [ Empty <$ P.char '.'
  , Tree  <$ P.char '#'
  ]

indexed :: [a] -> Map.Map Int a
indexed = Map.fromList . zip [0 ..]

lineP :: Parser Line
lineP = indexed <$> P.many1 caseP

gridP :: Parser Grid
gridP = indexed <$> lineP `P.sepEndBy1` P.newline <* P.eof

parse :: String -> Either P.ParseError Grid
parse = P.parse gridP ""

parseIO :: String -> IO Grid
parseIO txt = either (fail . show) pure (parse txt)