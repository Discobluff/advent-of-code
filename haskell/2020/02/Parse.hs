module Parse where

import Day02

import qualified Text.Parsec as P
import Text.Parsec.String (Parser)

number :: Parser Int
number = read <$> P.many1 P.digit

intervalP :: Parser Interval
intervalP = Interval <$> number <* P.char '-' <*> number

policyP :: Parser Policy
policyP = Policy <$> intervalP <* P.space <*> P.letter

inputP :: Parser Input
inputP = Input <$> policyP <* P.char ':' <* P.space <*> P.many1 P.letter

parse :: String -> Either P.ParseError [Input]
parse = traverse (P.parse inputP "") . lines